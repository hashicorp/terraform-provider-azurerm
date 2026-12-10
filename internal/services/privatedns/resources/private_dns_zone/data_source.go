// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package private_dns_zone

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/privatedns/2024-06-01/privatezones"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	privatednsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/privatedns/client"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Private DNS Zone.",
		Read:        dataSourcePrivateDnsZoneRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Private DNS Zone.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": {
					Description: "The name of the Resource Group where the Private DNS Zone exists. If the name of the Resource Group is not provided, the first Private DNS Zone from the list of Private DNS Zones in your subscription that matches `name` will be returned.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},

				"number_of_record_sets": {
					Description: "The number of recordsets currently in the zone.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"max_number_of_record_sets": {
					Description: "Maximum number of recordsets that can be created in this Private Zone.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"max_number_of_virtual_network_links": {
					Description: "Maximum number of Virtual Networks that can be linked to this Private Zone.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"max_number_of_virtual_network_links_with_registration": {
					Description: "Maximum number of Virtual Networks that can be linked to this Private Zone with registration enabled.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourcePrivateDnsZoneRead(d *pluginsdk.ResourceData, meta any) error {
	client := privatednsclient.From(meta)
	resourceGroupsClient := resourceclient.From(meta).ResourceGroupsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := privatezones.NewPrivateDnsZoneID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	if id.ResourceGroupName == "" {
		// we need to discover the Private DNS Zone's resource group
		subscriptionResourceId := commonids.NewSubscriptionID(subscriptionId)
		zoneId, err := client.FindPrivateDnsZoneId(ctx, resourceGroupsClient, subscriptionResourceId, id.PrivateDnsZoneName)
		if err != nil {
			return err
		}

		if zoneId == nil {
			return fmt.Errorf("unable to determine the Resource Group for Private DNS Zone %q in Subscription %q", id.PrivateDnsZoneName, id.SubscriptionId)
		}

		id.ResourceGroupName = zoneId.ResourceGroupName
	}

	resp, err := client.PrivateZonesClient.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("reading %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.PrivateDnsZoneName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("number_of_record_sets", props.NumberOfRecordSets)
			d.Set("max_number_of_record_sets", props.MaxNumberOfRecordSets)
			d.Set("max_number_of_virtual_network_links", props.MaxNumberOfVirtualNetworkLinks)
			d.Set("max_number_of_virtual_network_links_with_registration", props.MaxNumberOfVirtualNetworkLinksWithRegistration)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
