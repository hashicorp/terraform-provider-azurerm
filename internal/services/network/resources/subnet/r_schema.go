// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/ipampools"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/routetables"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/serviceendpointpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/subnets"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func subnetSchema() map[string]*pluginsdk.Schema {
	s := map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the subnet.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"virtual_network_name": {
			Description: "The name of the Virtual Network to which to attach the subnet.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"address_prefixes": {
			Description: "The address prefixes to use for the subnet.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			MinItems:    1,
			DiffSuppressFunc: func(_, old, new string, d *schema.ResourceData) bool {
				// If `ip_address_pool` is used instead of `address_prefixes` there is a perpetual diff
				// due to the API returning a CIDR range provisioned by the IP Address Management Pool.
				// Note: using `GetRawConfig` to avoid suppressing a diff if a user updates from `ip_address_pool` to `address_prefixes`.
				rawIpAddressPool := d.GetRawConfig().AsValueMap()["ip_address_pool"]
				if !rawIpAddressPool.IsNull() && (!rawIpAddressPool.IsKnown() || len(rawIpAddressPool.AsValueSlice()) > 0) {
					return true
				}

				return false
			},
			ExactlyOneOf: []string{"address_prefixes", "ip_address_pool"},
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"service_endpoint": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			// Temporary solution, see function notes for detail.
			DiffSuppressFunc: subnetServiceEndpointDiffSuppress,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"service": {
						Description:  "The name of the Service endpoint to associate with the subnet.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.SubnetServiceEndpointName(),
					},
					"network_identifier": {
						Description:  "The ARM resource ID of the network identifier to associate with the service endpoint.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: azure.ValidateResourceID,
					},
				},
			},
		},

		"service_endpoint_policy_ids": {
			Description: "The list of IDs of Service Endpoint Policies to associate with the subnet.",
			Type:        pluginsdk.TypeSet,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: serviceendpointpolicies.ValidateServiceEndpointPolicyID,
			},
		},

		"sharing_scope": {
			Description: "The sharing scope of the subnet.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// todo "Tenant" is only supported until https://github.com/Azure/azure-rest-api-specs/issues/36446 is addressed
			ValidateFunc: validation.StringInSlice([]string{string(subnets.SharingScopeTenant)}, false),
		},

		"delegation": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "A name for this delegation.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
					"service_delegation": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "The name of service to delegate to.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.SubnetDelegationServiceNames, false),
								},

								"actions": {
									Description: "A list of Actions which should be delegated. This list is specific to the service to delegate to.",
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

		"ip_address_pool": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: []string{"address_prefixes", "ip_address_pool"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description:  "The ID of the Network Manager IP Address Management (IPAM) Pool.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: ipampools.ValidateIPamPoolID,
					},

					"number_of_ip_addresses": {
						Description: "The number of IP addresses to allocated to the subnet.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringMatch(
							regexp.MustCompile(`^[1-9]\d*$`),
							"`number_of_ip_addresses` must be a string that represents a positive number",
						),
					},

					"allocated_ip_address_prefixes": {
						Description: "The list of IP address prefixes allocated to the subnet.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},

		"default_outbound_access_enabled": {
			Description: "Enable default outbound access to the internet for the subnet.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"private_endpoint_network_policies": {
			Description:  "Enable or Disable network policies for the Private Endpoint on the subnet.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(subnets.VirtualNetworkPrivateEndpointNetworkPoliciesDisabled),
			ValidateFunc: validation.StringInSlice(subnets.PossibleValuesForVirtualNetworkPrivateEndpointNetworkPolicies(), false),
		},

		"private_link_service_network_policies_enabled": {
			Description: "Enable or Disable network policies for the Private Link Service on the subnet.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"network_security_group_id_wo": {
			Description:  "The ID of the Network Security Group to associate with the subnet.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			WriteOnly:    true,
			ValidateFunc: networksecuritygroups.ValidateNetworkSecurityGroupID,
			RequiredWith: []string{"network_security_group_id_wo_version"},
		},

		"network_security_group_id_wo_version": {
			Description:  "An integer that must be incremented whenever `network_security_group_id_wo` is updated.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(1),
			RequiredWith: []string{"network_security_group_id_wo"},
		},

		"network_security_group_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"route_table_id_wo": {
			Description:  "The ID of the Route Table to associate with the subnet.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			WriteOnly:    true,
			ValidateFunc: routetables.ValidateRouteTableID,
			RequiredWith: []string{"route_table_id_wo_version"},
		},

		"route_table_id_wo_version": {
			Description:  "An integer that must be incremented whenever `route_table_id_wo` is updated.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(1),
			RequiredWith: []string{"route_table_id_wo"},
		},

		"route_table_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}

	if !features.SixPointOh() {
		delegation := s["delegation"].Elem.(*pluginsdk.Resource)
		serviceDelegation := delegation.Schema["service_delegation"].Elem.(*pluginsdk.Resource)

		serviceDelegation.Schema["actions"] = &pluginsdk.Schema{
			Type:     pluginsdk.TypeSet,
			Optional: true,
			// Note: O+C because Azure ignores configured values and returns the actions fixed by the delegated service, so omitting this would otherwise cause a persistent diff
			Computed:   true,
			Deprecated: "`delegation.service_delegation.actions` will become read-only in v6.0 of the AzureRM Provider, since this property is read-only in the Azure API and any configured value is ignored",
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
				ValidateFunc: validation.StringInSlice([]string{
					"Microsoft.Network/networkinterfaces/*",
					"Microsoft.Network/publicIPAddresses/join/action",
					"Microsoft.Network/publicIPAddresses/read",
					"Microsoft.Network/virtualNetworks/read",
					"Microsoft.Network/virtualNetworks/subnets/action",
					"Microsoft.Network/virtualNetworks/subnets/join/action",
					"Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action",
					"Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action",
				}, false),
			},
		}
	}

	return s
}
