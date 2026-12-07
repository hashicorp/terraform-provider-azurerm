// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_hub

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func virtualHubSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Virtual Hub.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.VirtualHubName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"address_prefix": {
			Description:  "The Address Prefix which should be used for this Virtual Hub. [The address prefix subnet cannot be smaller than a `/24`. Azure recommends using a `/23`](https://learn.microsoft.com/azure/virtual-wan/virtual-wan-faq#what-is-the-recommended-hub-address-space-during-hub-creation).",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsCIDRIPv4,
		},

		"branch_to_branch_traffic_enabled": {
			Description: "Boolean flag to specify whether branch to branch traffic is allowed.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"sku": {
			Description: "The SKU of the Virtual Hub.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"Basic",
				"Standard",
			}, false),
		},

		"virtual_wan_id": {
			Description:  "The ID of a Virtual WAN within which the Virtual Hub should be created.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVirtualWANID,
		},

		"virtual_router_asn": {
			Description: "The Autonomous System Number of the Virtual Hub BGP router.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"virtual_router_ips": {
			Description: "The IP addresses of the Virtual Hub BGP router.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"route": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"address_prefixes": {
						Description: "A list of Address Prefixes.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsCIDRIPv4,
						},
					},
					"next_hop_ip_address": {
						Description:  "The IP Address that packets should be forwarded to as the Next Hop.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.IsIPv4Address,
					},
				},
			},
		},

		"tags": commonschema.Tags(),

		"hub_routing_preference": {
			Description:  "The hub routing preference.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(virtualwans.HubRoutingPreferenceExpressRoute),
			ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForHubRoutingPreference(), false),
		},

		"default_route_table_id": {
			Description: "The ID of the default Route Table in the Virtual Hub.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"virtual_router_auto_scale_min_capacity": {
			Description:  "Minimum instance capacity for the scaling configuration of the Virtual Hub Router.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      2,
			ValidateFunc: validation.IntAtLeast(2),
		},
	}
}
