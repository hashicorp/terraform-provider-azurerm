// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package express_route_circuit_peering

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/expressroutecircuitpeerings"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	expressrouteclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/expressroute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing ExpressRoute Circuit Peering.",
		Read:        dataSourceExpressRouteCircuitPeeringRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"peering_type": {
					Description:  "The type of the ExpressRoute Circuit Peering.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(expressroutecircuitpeerings.PossibleValuesForExpressRoutePeeringType(), false),
				},

				"express_route_circuit_name": {
					Description:  "The name of the ExpressRoute Circuit in which to create the Peering.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"primary_peer_address_prefix": {
					Description: "The primary peer address prefix.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_peer_address_prefix": {
					Description: "The secondary peer address prefix.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ipv4_enabled": {
					Description: "Whether IPv4 is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"ipv6": {
					Description: "A block describing the IPv6 configuration, if enabled.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"microsoft_peering": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"advertised_public_prefixes": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"customer_asn": {
											Type:     pluginsdk.TypeInt,
											Computed: true,
										},

										"routing_registry_name": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},

										"advertised_communities": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
									},
								},
							},

							"primary_peer_address_prefix": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"secondary_peer_address_prefix": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"enabled": {
								Type:     pluginsdk.TypeBool,
								Computed: true,
							},

							"route_filter_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"microsoft_peering_config": {
					Description: "A block describing the Microsoft Peering configuration, if applicable.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"advertised_public_prefixes": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"customer_asn": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"routing_registry_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"advertised_communities": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"vlan_id": {
					Description: "The VLAN ID used for this peering.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"shared_key": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"peer_asn": {
					Type:     pluginsdk.TypeInt,
					Computed: true,
				},

				"azure_asn": {
					Description: "The ASN used by Azure for the peering.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"primary_azure_port": {
					Description: "The primary port used by Azure for this peering.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_azure_port": {
					Description: "The secondary port used by Azure for this peering.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"route_filter_id": {
					Description: "The ID of the Route Filter.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"gateway_manager_etag": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},
			}
		}),
	}
}

func dataSourceExpressRouteCircuitPeeringRead(d *pluginsdk.ResourceData, meta any) error {
	client := expressrouteclient.From(meta).ExpressRouteCircuitPeerings
	ctx, cancel := timeouts.ForRead(meta, d)
	subscriptionId := account.From(meta).SubscriptionId
	defer cancel()

	id := commonids.NewExpressRouteCircuitPeeringID(subscriptionId, d.Get("resource_group_name").(string), d.Get("express_route_circuit_name").(string), d.Get("peering_type").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("peering_type", id.PeeringName)
	d.Set("express_route_circuit_name", id.CircuitName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("azure_asn", props.AzureASN)
			d.Set("peer_asn", props.PeerASN)
			d.Set("primary_azure_port", props.PrimaryAzurePort)
			d.Set("secondary_azure_port", props.SecondaryAzurePort)
			d.Set("primary_peer_address_prefix", props.PrimaryPeerAddressPrefix)
			d.Set("secondary_peer_address_prefix", props.SecondaryPeerAddressPrefix)
			d.Set("vlan_id", props.VlanId)
			d.Set("gateway_manager_etag", props.GatewayManagerEtag)
			d.Set("ipv4_enabled", pointer.From(props.State) == expressroutecircuitpeerings.ExpressRoutePeeringStateEnabled)

			routeFilterId := ""
			if props.RouteFilter != nil && props.RouteFilter.Id != nil {
				routeFilterId = *props.RouteFilter.Id
			}
			d.Set("route_filter_id", routeFilterId)

			if err := d.Set("microsoft_peering_config", flattenExpressRouteCircuitPeeringMicrosoftConfig(props.MicrosoftPeeringConfig)); err != nil {
				return fmt.Errorf("setting `microsoft_peering_config`: %+v", err)
			}
			if err := d.Set("ipv6", flattenExpressRouteCircuitIpv6PeeringConfig(props.IPv6PeeringConfig)); err != nil {
				return fmt.Errorf("setting `ipv6`: %+v", err)
			}
		}
	}

	return nil
}
