// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_gateway

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func vpnGatewaySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this VPN Gateway.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"virtual_hub_id": {
			Description:  "The ID of the Virtual Hub within which this VPN Gateway should be created.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVirtualHubID,
		},

		"routing_preference": {
			Description: "Azure routing preference lets you choose how your traffic routes between Azure and the internet. You can choose to route traffic either via the Microsoft network (default value, `Microsoft Network`), or via the ISP network (public internet, set to `Internet`). More context of the configuration can be found in the [Microsoft Docs](https://learn.microsoft.com/azure/virtual-wan/virtual-wan-site-to-site-portal#gateway) to create a VPN Gateway.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			Default:     "Microsoft Network",
			ValidateFunc: validation.StringInSlice([]string{
				"Microsoft Network",
				"Internet",
			}, false),
		},

		"bgp_route_translation_for_nat_enabled": {
			Description: "Whether BGP route translation for NAT on this VPN Gateway is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"bgp_settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"asn": {
						Description: "The ASN of the BGP Speaker.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
						ForceNew:    true,
					},

					"peer_weight": {
						Description: "The weight added to Routes learned from this BGP Speaker.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
						ForceNew:    true,
					},

					"bgp_peering_address": {
						Description: "The Address which should be used for the BGP Peering.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"instance_0_bgp_peering_address": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"custom_ips": {
									Description: "A list of custom BGP peering addresses to assign to this instance.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.IsIPv4Address,
									},
								},

								"ip_configuration_id": {
									Description: "The pre-defined ID of VPN Gateway IP Configuration.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"default_ips": {
									Description: "The list of default BGP peering addresses which belong to the pre-defined VPN Gateway IP configuration.",
									Type:        pluginsdk.TypeSet,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"tunnel_ips": {
									Description: "The list of tunnel public IP addresses which belong to the pre-defined VPN Gateway IP configuration.",
									Type:        pluginsdk.TypeSet,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
							},
						},
					},

					"instance_1_bgp_peering_address": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"custom_ips": {
									Description: "A list of custom BGP peering addresses to assign to this instance.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.IsIPv4Address,
									},
								},

								"ip_configuration_id": {
									Description: "The pre-defined ID of VPN Gateway IP Configuration.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"default_ips": {
									Description: "The list of default BGP peering addresses which belong to the pre-defined VPN Gateway IP configuration.",
									Type:        pluginsdk.TypeSet,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"tunnel_ips": {
									Description: "The list of tunnel public IP addresses which belong to the pre-defined VPN Gateway IP configuration.",
									Type:        pluginsdk.TypeSet,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
							},
						},
					},
				},
			},
		},

		"scale_unit": {
			Description:  "The Scale Unit for this VPN Gateway.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      1,
			ValidateFunc: validation.IntAtLeast(0),
		},

		"tags": commonschema.Tags(),

		"ip_configuration": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description: "The identifier of the IP configuration for the VPN Gateway.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"private_ip_address": {
						Description: "The private IP address of this IP configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"public_ip_address": {
						Description: "The public IP address of this IP configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},
	}
}
