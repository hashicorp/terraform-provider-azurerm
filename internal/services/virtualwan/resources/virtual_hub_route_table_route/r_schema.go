// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_hub_route_table_route

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func virtualHubRouteTableRouteSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"route_table_id": {
			Description:  "The ID of the Virtual Hub Route Table to link this route to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateHubRouteTableID,
		},

		"name": {
			Description:  "The name which should be used for this route.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"destinations": {
			Description: "A list of destination addresses for this route.",
			Type:        pluginsdk.TypeSet,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"destinations_type": {
			Description: "The type of destinations.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"CIDR",
				"ResourceId",
				"Service",
			}, false),
		},

		"next_hop": {
			Description:  "The next hop's resource ID.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: azure.ValidateResourceID,
		},

		"next_hop_type": {
			Description: "The type of next hop.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "ResourceId",
			ValidateFunc: validation.StringInSlice([]string{
				"ResourceId",
			}, false),
		},
	}
}
