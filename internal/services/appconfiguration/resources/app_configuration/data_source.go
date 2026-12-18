// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_configuration

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appconfiguration/2024-05-01/configurationstores"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appconfiguration/2024-05-01/replicas"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	appconfigurationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appconfiguration/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appconfiguration/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appconfiguration/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing App Configuration.",
		Read:        dataSourceAppConfigurationRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The Name of this App Configuration.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ConfigurationStoreName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"data_plane_proxy_authentication_mode": {
					Description: "The data plane proxy authentication mode.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"data_plane_proxy_private_link_delegation_enabled": {
					Description: "Whether data plane proxy Private Link delegation is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"encryption": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"identity_client_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"key_vault_key_identifier": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"endpoint": {
					Description: "The Endpoint used to access this App Configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"local_auth_enabled": {
					Description: "Whether local authentication methods are enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"primary_read_key": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"secret": {
								Description: "The Secret of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"connection_string": {
								Description: "The Connection String for this Access Key - consisting of the Endpoint, ID and Secret.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"primary_write_key": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"secret": {
								Description: "The Secret of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"connection_string": {
								Description: "The Connection String for this Access Key - consisting of the Endpoint, ID and Secret.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"public_network_access": {
					Description: "The Public Network Access setting of this App Configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"public_network_access_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"purge_protection_enabled": {
					Description: "Whether Purge Protection is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"replica": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the App Configuration Replica.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"id": {
								Description: "The ID of the App Configuration Replica.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"location": commonschema.LocationComputed(),
							"endpoint": {
								Description: "The URL of the App Configuration Replica.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"secondary_read_key": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"secret": {
								Description: "The Secret of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"connection_string": {
								Description: "The Connection String for this Access Key - consisting of the Endpoint, ID and Secret.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"secondary_write_key": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"secret": {
								Description: "The Secret of the Access Key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
							"connection_string": {
								Description: "The Connection String for this Access Key - consisting of the Endpoint, ID and Secret.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"sku": {
					Description: "The name of the SKU used for this App Configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"soft_delete_retention_days": {
					Description: "The number of days that items should be retained for once soft-deleted.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceAppConfigurationRead(d *pluginsdk.ResourceData, meta any) error {
	client := appconfigurationclient.From(meta).ConfigurationStoresClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	resourceGroup := d.Get("resource_group_name").(string)

	id := configurationstores.NewConfigurationStoreID(subscriptionId, resourceGroup, name)
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	resultPage, err := client.ListKeysComplete(ctx, id)
	if err != nil {
		return fmt.Errorf("retrieving access keys for %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		d.Set("sku", model.Sku.Name)

		if props := model.Properties; props != nil {
			if dataPlaneProxy := props.DataPlaneProxy; dataPlaneProxy != nil {
				d.Set("data_plane_proxy_authentication_mode", pointer.FromEnum(dataPlaneProxy.AuthenticationMode))
				d.Set("data_plane_proxy_private_link_delegation_enabled", pointer.From(dataPlaneProxy.PrivateLinkDelegation) == configurationstores.PrivateLinkDelegationEnabled)
			}

			d.Set("endpoint", props.Endpoint)
			d.Set("encryption", helpers.FlattenAppConfigurationEncryption(props.Encryption))
			d.Set("public_network_access", pointer.FromEnum(props.PublicNetworkAccess))
			d.Set("soft_delete_retention_days", props.SoftDeleteRetentionInDays)

			localAuthEnabled := true
			if props.DisableLocalAuth != nil {
				localAuthEnabled = !(*props.DisableLocalAuth)
			}

			d.Set("local_auth_enabled", localAuthEnabled)
			d.Set("purge_protection_enabled", pointer.From(props.EnablePurgeProtection))
		}

		accessKeys := flattenAppConfigurationAccessKeys(resultPage.Items)
		d.Set("primary_read_key", accessKeys.primaryReadKey)
		d.Set("primary_write_key", accessKeys.primaryWriteKey)
		d.Set("secondary_read_key", accessKeys.secondaryReadKey)
		d.Set("secondary_write_key", accessKeys.secondaryWriteKey)

		flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		replicasClient := appconfigurationclient.From(meta).ReplicasClient
		resp, err := replicasClient.ListByConfigurationStoreComplete(ctx, replicas.NewConfigurationStoreID(id.SubscriptionId, id.ResourceGroupName, id.ConfigurationStoreName))
		if err != nil {
			return fmt.Errorf("retrieving replicas for %s: %+v", id, err)
		}

		replica, err := helpers.FlattenAppConfigurationReplicas(resp.Items)
		if err != nil {
			return fmt.Errorf("flattening replicas for %s: %+v", id, err)
		}

		d.Set("replica", replica)

		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}
