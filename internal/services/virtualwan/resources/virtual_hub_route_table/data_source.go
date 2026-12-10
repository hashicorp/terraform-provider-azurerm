// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_hub_route_table

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	virtualwanclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Uses this data source to access information about an existing Virtual Hub Route Table.",
		Read:        dataSourceVirtualHubRouteTableRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Virtual Hub Route Table.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.HubRouteTableName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"virtual_hub_name": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.VirtualHubName,
				},

				"virtual_hub_id": {
					Description: "The ID of the Virtual Hub within which this Route Table is created.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"labels": {
					Description: "List of labels associated with this Route Table.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"route": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name which is used for this route.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"destinations": {
								Description: "A list of destination addresses for this route.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"destinations_type": {
								Description: "The type of destinations.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"next_hop": {
								Description: "The next hop's resource ID.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"next_hop_type": {
								Description: "The type of next hop.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceVirtualHubRouteTableRead(d *pluginsdk.ResourceData, meta any) error {
	client := virtualwanclient.From(meta).VirtualWANs
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := virtualwans.NewHubRouteTableID(subscriptionId, d.Get("resource_group_name").(string), d.Get("virtual_hub_name").(string), d.Get("name").(string))

	resp, err := client.HubRouteTablesGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.HubRouteTableName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("virtual_hub_name", id.VirtualHubName)
	d.Set("virtual_hub_id", virtualwans.NewVirtualHubID(id.SubscriptionId, id.ResourceGroupName, id.VirtualHubName).ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("labels", pluginsdk.FlattenSlice(props.Labels))

			if err := d.Set("route", flattenVirtualHubRouteTableHubRoutes(props.Routes)); err != nil {
				return fmt.Errorf("setting `route`: %+v", err)
			}
		}
	}

	return nil
}
