// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package point_to_site_vpn_gateway

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func pointToSiteVpnGatewaySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Point-to-Site VPN Gateway.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"virtual_hub_id": {
			Description:  "The ID of the Virtual Hub where this Point-to-Site VPN Gateway should exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVirtualHubID,
		},

		"vpn_server_configuration_id": {
			Description:  "The ID of the VPN Server Configuration which this Point-to-Site VPN Gateway should use.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVpnServerConfigurationID,
		},

		"connection_configuration": {
			Type:     pluginsdk.TypeList,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name which should be used for this Connection Configuration.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"vpn_client_address_pool": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"address_prefixes": {
									Description: "A list of CIDR Ranges which should be used as Address Prefixes.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.IsCIDRIPv4,
									},
								},
							},
						},
					},

					"route": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"associated_route_table_id": {
									Description:  "The Virtual Hub Route Table resource ID associated with this Routing Configuration.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: virtualwans.ValidateHubRouteTableID,
								},

								"inbound_route_map_id": {
									Description:  "The resource ID of the Route Map associated with this Routing Configuration for inbound learned routes.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: virtualwans.ValidateRouteMapID,
								},

								"outbound_route_map_id": {
									Description:  "The resource ID of the Route Map associated with this Routing Configuration for outbound advertised routes.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: virtualwans.ValidateRouteMapID,
								},

								"propagated_route_table": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"ids": {
												Description: "The list of Virtual Hub Route Table resource ID which the routes will be propagated to.",
												Type:        pluginsdk.TypeList,
												Required:    true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: virtualwans.ValidateHubRouteTableID,
												},
											},

											"labels": {
												Description: "The list of labels to logically group Virtual Hub Route Tables which the routes will be propagated to.",
												Type:        pluginsdk.TypeSet,
												Optional:    true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: validation.StringIsNotEmpty,
												},
											},
										},
									},
								},
							},
						},
					},

					"configuration_policy_group_associations": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: virtualwans.ValidateConfigurationPolicyGroupID,
						},
					},

					"internet_security_enabled": {
						Description: "Whether Internet Security should be enabled to secure internet traffic.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"scale_unit": {
			Description:  "The [Scale Unit](https://learn.microsoft.com/azure/virtual-wan/virtual-wan-faq#what-is-a-virtual-wan-gateway-scale-unit) for this Point-to-Site VPN Gateway.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},

		"routing_preference_internet_enabled": {
			Description: "Whether the Routing Preference for the Public IP Interface of the VPN Gateway is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"dns_servers": {
			Description: "A list of IP Addresses of DNS Servers for the Point-to-Site VPN Gateway.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.IsIPv4Address,
			},
		},

		"tags": commonschema.Tags(),
	}
}
