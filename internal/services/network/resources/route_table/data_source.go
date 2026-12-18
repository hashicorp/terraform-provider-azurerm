// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route_table

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/routetables"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Route Table.",
		Read:        dataSourceRouteTableRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Route Table.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"bgp_route_propagation_enabled": {
					Description: "Boolean flag which controls propagation of routes learned by BGP on that Route Table.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"location": commonschema.LocationComputed(),

				"route": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Route.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"address_prefix": {
								Description: "The destination CIDR to which the route applies.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"next_hop_type": {
								Description: "The type of Azure hop the packet should be sent to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"next_hop_in_ip_address": {
								Description: "Contains the IP address packets should be forwarded to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"subnets": {
					Description: "The collection of Subnets associated with this Route Table.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceRouteTableRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).RouteTables
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := routetables.NewRouteTableID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, routetables.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("making Read request on %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.RouteTableName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		if props := model.Properties; props != nil {
			if err := d.Set("route", flattenRouteTableDataSourceRoutes(props.Routes)); err != nil {
				return err
			}

			if err := d.Set("subnets", flattenRouteTableDataSourceSubnets(props.Subnets)); err != nil {
				return err
			}

			if err := d.Set("bgp_route_propagation_enabled", !pointer.From(props.DisableBgpRoutePropagation)); err != nil {
				return err
			}
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}

func flattenRouteTableDataSourceRoutes(input *[]routetables.Route) []any {
	results := make([]any, 0)

	if routes := input; routes != nil {
		for _, route := range *routes {
			r := make(map[string]any)

			r["name"] = *route.Name

			if props := route.Properties; props != nil {
				r["address_prefix"] = *props.AddressPrefix
				r["next_hop_type"] = string(props.NextHopType)
				if ip := props.NextHopIPAddress; ip != nil {
					r["next_hop_in_ip_address"] = *ip
				}
			}

			results = append(results, r)
		}
	}

	return results
}

func flattenRouteTableDataSourceSubnets(subnets *[]routetables.Subnet) []string {
	output := make([]string, 0)

	if subnets != nil {
		for _, subnet := range *subnets {
			output = append(output, *subnet.Id)
		}
	}

	return output
}
