// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_connectivity_configuration

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/connectivityconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkmanagerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/networkmanager/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type ManagerConnectivityConfigurationDataSourceModel struct {
	Name                                string                                          `tfschema:"name"`
	NetworkManagerId                    string                                          `tfschema:"network_manager_id"`
	AppliesToGroups                     []ConnectivityGroupItemModel                    `tfschema:"applies_to_group"`
	ConnectedGroupAddressOverlapEnabled bool                                            `tfschema:"connected_group_address_overlap_enabled"`
	ConnectedGroupPrivateEndpointsScale string                                          `tfschema:"connected_group_private_endpoints_scale"`
	ConnectivityTopology                connectivityconfigurations.ConnectivityTopology `tfschema:"connectivity_topology"`
	DeleteExistingPeeringEnabled        bool                                            `tfschema:"delete_existing_peering_enabled"`
	Description                         string                                          `tfschema:"description"`
	GlobalMeshEnabled                   bool                                            `tfschema:"global_mesh_enabled"`
	Hub                                 []HubModel                                      `tfschema:"hub"`
	PeeringEnforcementEnabled           bool                                            `tfschema:"peering_enforcement_enabled"`
}

func (r DataSource) ResourceType() string {
	return "azurerm_network_manager_connectivity_configuration"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing Network Manager Connectivity Configuration."
}

func (r DataSource) ModelObject() any {
	return &ManagerConnectivityConfigurationDataSourceModel{}
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Network Manager Connectivity Configuration.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"network_manager_id": {
			Description:  "The ID of the Network Manager.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: connectivityconfigurations.ValidateNetworkManagerID,
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"applies_to_group": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"group_connectivity": {
						Description: "The group connectivity type.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"global_mesh_enabled": {
						Description: "Whether global mesh is supported.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"network_group_id": {
						Description: "The ID of the Network Manager Network Group.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"use_hub_gateway": {
						Description: "Whether hub gateway is used.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},
				},
			},
		},

		"connected_group_address_overlap_enabled": {
			Description: "Whether connected group address overlap is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"connected_group_private_endpoints_scale": {
			Description: "The scale of Private Endpoints allowed in the connected group.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"connectivity_topology": {
			Description: "The connectivity topology type.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"delete_existing_peering_enabled": {
			Description: "Whether deleting existing Virtual Network Peering in the Connectivity Configuration affected scope is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"description": {
			Description: "The description of the Connectivity Configuration.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"hub": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"resource_id": {
						Description: "The resource ID used as hub in Hub and Spoke topology.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"resource_type": {
						Description: "The resource type used as hub in Hub and Spoke topology.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"global_mesh_enabled": {
			Description: "Whether global mesh is supported.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"peering_enforcement_enabled": {
			Description: "Whether peering enforcement is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := networkmanagerclient.From(metadata.Client).ConnectivityConfigurations

			var state ManagerConnectivityConfigurationDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			networkManagerId, err := connectivityconfigurations.ParseNetworkManagerID(state.NetworkManagerId)
			if err != nil {
				return err
			}

			id := connectivityconfigurations.NewConnectivityConfigurationID(networkManagerId.SubscriptionId, networkManagerId.ResourceGroupName, networkManagerId.NetworkManagerName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s does not exist", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := resp.Model; model != nil {
				if properties := model.Properties; properties != nil {
					state.AppliesToGroups = flattenConnectivityGroupItemModel(properties.AppliesToGroups)
					state.ConnectivityTopology = properties.ConnectivityTopology
					state.DeleteExistingPeeringEnabled = flattenDeleteExistingPeering(properties.DeleteExistingPeering)
					state.GlobalMeshEnabled = flattenConnectivityConfIsGlobal(properties.IsGlobal)
					state.Hub = flattenHubModel(properties.Hubs)
					state.Description = pointer.From(properties.Description)
					state.ConnectedGroupAddressOverlapEnabled = true

					if properties.ConnectivityCapabilities != nil {
						state.ConnectedGroupAddressOverlapEnabled = flattenConnectedGroupAddressOverlap(properties.ConnectivityCapabilities.ConnectedGroupAddressOverlap)
						state.ConnectedGroupPrivateEndpointsScale = string(properties.ConnectivityCapabilities.ConnectedGroupPrivateEndpointsScale)
						state.PeeringEnforcementEnabled = flattenPeeringEnforcement(properties.ConnectivityCapabilities.PeeringEnforcement)
					}
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
