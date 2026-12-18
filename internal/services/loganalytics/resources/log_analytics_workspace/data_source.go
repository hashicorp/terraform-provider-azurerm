// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package log_analytics_workspace

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/operationalinsights/2020-08-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	loganalyticsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/loganalytics/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Log Analytics (formally Operational Insights) Workspace.",
		Read:        dataSourceLogAnalyticsWorkspaceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"sku": {
					Description: "The SKU of the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"retention_in_days": {
					Description: "The workspace data retention in days.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"daily_quota_gb": {
					Description: "The workspace daily quota for ingestion in GB.",
					Type:        pluginsdk.TypeFloat,
					Computed:    true,
				},

				"internet_ingestion_access_type": {
					Description: "The public network access type for ingestion into the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"internet_query_access_type": {
					Description: "The public network access type for querying the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"workspace_id": {
					Description: "The Workspace (or Customer) ID for the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_shared_key": {
					Description: "The Primary shared key for the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_shared_key": {
					Description: "The Secondary shared key for the Log Analytics Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceLogAnalyticsWorkspaceRead(d *pluginsdk.ResourceData, meta any) error {
	client := loganalyticsclient.From(meta).SharedKeyWorkspacesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	resGroup := d.Get("resource_group_name").(string)
	id := workspaces.NewWorkspaceID(subscriptionId, resGroup, name)

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("log analytics workspaces %q (Resource Group %q) was not found", name, resGroup)
		}
		return fmt.Errorf("making Read request on AzureRM Log Analytics workspaces '%s': %+v", name, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.WorkspaceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(&model.Location))

		if props := model.Properties; props != nil {
			d.Set("workspace_id", pointer.From(props.CustomerId))

			sku := ""
			if props.Sku != nil {
				sku = string(props.Sku.Name)
			}
			d.Set("sku", sku)

			d.Set("retention_in_days", pointer.From(props.RetentionInDays))

			if props.WorkspaceCapping != nil && props.WorkspaceCapping.DailyQuotaGb != nil {
				d.Set("daily_quota_gb", props.WorkspaceCapping.DailyQuotaGb)
			} else {
				d.Set("daily_quota_gb", pointer.To(-1))
			}

			d.Set("internet_ingestion_access_type", pointer.FromEnum(props.PublicNetworkAccessForIngestion))
			d.Set("internet_query_access_type", pointer.FromEnum(props.PublicNetworkAccessForQuery))
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	sharedKeysResp, err := client.SharedKeysGetSharedKeys(ctx, id)
	if err != nil {
		log.Printf("[ERROR] Unable to List Shared keys for Log Analytics workspaces %s: %+v", name, err)
	} else {
		if sharedKeysModel := sharedKeysResp.Model; sharedKeysModel != nil {
			d.Set("primary_shared_key", pointer.From(sharedKeysModel.PrimarySharedKey))

			d.Set("secondary_shared_key", pointer.From(sharedKeysModel.SecondarySharedKey))
		}
	}
	return nil
}
