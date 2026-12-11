// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/search/2025-05-01/adminkeys"
	"github.com/hashicorp/go-azure-sdk/resource-manager/search/2025-05-01/querykeys"
	"github.com/hashicorp/go-azure-sdk/resource-manager/search/2025-05-01/services"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	searchclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/search/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Search Service.",
		Read:        dataSourceSearchServiceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Search Service.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"customer_managed_key_encryption_compliance_status": {
					Description: "Describes whether the Search Service is compliant or not with respect to having non-customer encrypted resources. If a service has more than one non-customer encrypted resource and `Enforcement` is `enabled` then the service will be marked as `NonCompliant`. If all the resources are customer encrypted, then the service will be marked as `Compliant`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"endpoint": {
					Description: "The endpoint used to connect to this Search Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"replica_count": {
					Description: "The number of replicas which have been created.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"partition_count": {
					Description: "The number of partitions which have been created.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"primary_key": {
					Description: "The Primary Key used for Search Service Administration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_key": {
					Description: "The Secondary Key used for Search Service Administration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"query_keys": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of this Query Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"key": {
								Description: "The value of this Query Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"public_network_access_enabled": {
					Description: "Whether public network access is enabled for this resource.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"identity": commonschema.SystemOrUserAssignedIdentityComputed(),

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceSearchServiceRead(d *pluginsdk.ResourceData, meta any) error {
	client := searchclient.From(meta).ServicesClient
	subscriptionID := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := services.NewSearchServiceID(subscriptionID, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, services.GetOperationOptions{})
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id.ID())
		}

		return fmt.Errorf("reading Search Service: %+v", err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			partitionCount := 1
			replicaCount := 1
			publicNetworkAccess := true
			endpoint := ""

			if props.EncryptionWithCmk != nil {
				d.Set("customer_managed_key_encryption_compliance_status", pointer.FromEnum(props.EncryptionWithCmk.EncryptionComplianceStatus))
			}

			if count := props.PartitionCount; count != nil {
				partitionCount = int(*count)
			}

			if count := props.ReplicaCount; count != nil {
				replicaCount = int(*count)
			}

			if props.PublicNetworkAccess != nil {
				publicNetworkAccess = strings.EqualFold(pointer.FromEnum(props.PublicNetworkAccess), string(services.PublicNetworkAccessEnabled))
			}

			if props.Endpoint != nil {
				endpoint = pointer.From(props.Endpoint)
			}

			d.Set("partition_count", partitionCount)
			d.Set("replica_count", replicaCount)
			d.Set("public_network_access_enabled", publicNetworkAccess)
			d.Set("endpoint", endpoint)
		}

		flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err = d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	primaryKey := ""
	secondaryKey := ""
	adminKeysClient := searchclient.From(meta).AdminKeysClient
	adminKeysId, err := adminkeys.ParseSearchServiceID(d.Id())
	if err != nil {
		return err
	}
	adminKeysResp, err := adminKeysClient.Get(ctx, *adminKeysId, adminkeys.GetOperationOptions{})
	if err != nil && !response.WasStatusCode(adminKeysResp.HttpResponse, http.StatusForbidden) {
		return fmt.Errorf("retrieving Admin Keys for %s: %+v", id, err)
	}
	if model := adminKeysResp.Model; model != nil {
		primaryKey = pointer.From(model.PrimaryKey)
		secondaryKey = pointer.From(model.SecondaryKey)
	}
	d.Set("primary_key", primaryKey)
	d.Set("secondary_key", secondaryKey)

	queryKeysClient := searchclient.From(meta).QueryKeysClient
	queryKeysId, err := querykeys.ParseSearchServiceID(d.Id())
	if err != nil {
		return err
	}
	queryKeysResp, err := queryKeysClient.ListBySearchService(ctx, *queryKeysId, querykeys.ListBySearchServiceOperationOptions{})
	if err != nil && !response.WasStatusCode(queryKeysResp.HttpResponse, http.StatusForbidden) {
		return fmt.Errorf("retrieving Query Keys for %s: %+v", id, err)
	}
	if err := d.Set("query_keys", flattenSearchQueryKeys(queryKeysResp.Model)); err != nil {
		return fmt.Errorf("setting `query_keys`: %+v", err)
	}

	return nil
}
