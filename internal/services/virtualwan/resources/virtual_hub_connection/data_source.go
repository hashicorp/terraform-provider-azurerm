// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_hub_connection

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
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
		Description: "Uses this data source to access information about an existing Virtual Hub Connection.",
		Read:        dataSourceVirtualHubConnectionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Connection which should be retrieved.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.VirtualHubConnectionName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"virtual_hub_name": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.VirtualHubName,
				},

				"virtual_hub_id": {
					Description: "The ID of the Virtual Hub within which this connection is created.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"remote_virtual_network_id": {
					Description: "The ID of the Virtual Network which the Virtual Hub is connected.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"internet_security_enabled": {
					Description: "Whether Internet Security is enabled to secure internet traffic on this connection.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"routing": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"associated_route_table_id": {
								Description: "The ID of the Route Table associated with this Virtual Hub connection.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"inbound_route_map_id": {
								Description: "The ID of the Route Map associated with this Routing Configuration for inbound learned routes.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"outbound_route_map_id": {
								Description: "The ID of the Route Map associated with this Routing Configuration for outbound advertised routes.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"propagated_route_table": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"labels": {
											Description: "The list of labels assigned to this Route Table.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"route_table_ids": {
											Description: "A list of Route Table IDs associated with this Virtual Hub Connection.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
									},
								},
							},

							"static_vnet_local_route_override_criteria": {
								Description: "The static VNet local route override criteria that is used to determine whether NVA in spoke VNet is bypassed for traffic with destination in spoke VNet.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"static_vnet_propagate_static_routes_enabled": {
								Description: "Whether the static routes are propagated to the Virtual Hub.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							// lintignore:XS003
							"static_vnet_route": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The name which is used for this Static Route.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"address_prefixes": {
											Description: "A list of CIDR Ranges which are used as Address Prefixes.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"next_hop_ip_address": {
											Description: "The IP Address which is used for the Next Hop.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceVirtualHubConnectionRead(d *pluginsdk.ResourceData, meta any) error {
	client := virtualwanclient.From(meta).VirtualWANs
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := virtualwans.NewHubVirtualNetworkConnectionID(subscriptionId, d.Get("resource_group_name").(string), d.Get("virtual_hub_name").(string), d.Get("name").(string))

	resp, err := client.HubVirtualNetworkConnectionsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.HubVirtualNetworkConnectionName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("virtual_hub_name", id.VirtualHubName)
	d.Set("virtual_hub_id", virtualwans.NewVirtualHubID(id.SubscriptionId, id.ResourceGroupName, id.VirtualHubName).ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("internet_security_enabled", props.EnableInternetSecurity)
			remoteVirtualNetworkId := ""
			if props.RemoteVirtualNetwork != nil && props.RemoteVirtualNetwork.Id != nil {
				parsedRemoteVirtualNetworkId, err := commonids.ParseVirtualNetworkIDInsensitively(*props.RemoteVirtualNetwork.Id)
				if err != nil {
					return err
				}
				remoteVirtualNetworkId = parsedRemoteVirtualNetworkId.ID()
			}
			d.Set("remote_virtual_network_id", remoteVirtualNetworkId)

			if err := d.Set("routing", flattenVirtualHubConnectionRouting(props.RoutingConfiguration)); err != nil {
				return fmt.Errorf("setting `routing`: %+v", err)
			}
		}
	}

	return nil
}
