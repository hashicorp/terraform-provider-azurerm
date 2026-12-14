// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package express_route_connection

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/expressroutegateways"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func expressRouteConnectionSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Express Route Connection.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ExpressRouteConnectionName,
		},

		"express_route_circuit_peering_id": {
			Description:  "The ID of the Express Route Circuit Peering that this Express Route Connection connects with.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateExpressRouteCircuitPeeringID,
		},

		"express_route_gateway_id": {
			Description:  "The ID of the Express Route Gateway that this Express Route Connection connects with.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: expressroutegateways.ValidateExpressRouteGatewayID,
		},

		"authorization_key": {
			Description:  "The authorization key to establish the Express Route Connection.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsUUID,
		},

		"internet_security_enabled": {
			Description: "Whether Internet security is enabled for this Express Route Connection.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"express_route_gateway_bypass_enabled": {
			Description: "Specified whether Fast Path is enabled for Virtual Wan Firewall Hub.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"routing": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"inbound_route_map_id": {
						Description:  "The ID of the Route Map associated with this Express Route Connection for inbound routes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: virtualwans.ValidateRouteMapID,
					},

					"outbound_route_map_id": {
						Description:  "The ID of the Route Map associated with this Express Route Connection for outbound routes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: virtualwans.ValidateRouteMapID,
					},

					"associated_route_table_id": {
						Description:  "The ID of the Virtual Hub Route Table associated with this Express Route Connection.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: virtualwans.ValidateHubRouteTableID,
						AtLeastOneOf: []string{"routing.0.associated_route_table_id", "routing.0.propagated_route_table"},
					},

					"propagated_route_table": {
						Type:         pluginsdk.TypeList,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						MaxItems:     1,
						AtLeastOneOf: []string{"routing.0.associated_route_table_id", "routing.0.propagated_route_table"},
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"labels": {
									Description:  "The list of labels to logically group Route Tables.",
									Type:         pluginsdk.TypeSet,
									Optional:     true,
									Computed:     true, // azignore:AZS007 - pre-existing violation
									AtLeastOneOf: []string{"routing.0.propagated_route_table.0.labels", "routing.0.propagated_route_table.0.route_table_ids"},
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},

								"route_table_ids": {
									Description:  "A list of IDs of the Virtual Hub Route Table to propagate routes from Express Route Connection to the Route Table.",
									Type:         pluginsdk.TypeList,
									Optional:     true,
									Computed:     true, // azignore:AZS007 - pre-existing violation
									AtLeastOneOf: []string{"routing.0.propagated_route_table.0.labels", "routing.0.propagated_route_table.0.route_table_ids"},
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: virtualwans.ValidateHubRouteTableID,
									},
								},
							},
						},
					},
				},
			},
		},

		"routing_weight": {
			Description:  "The routing weight associated to the Express Route Connection.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 32000),
		},
	}
}
