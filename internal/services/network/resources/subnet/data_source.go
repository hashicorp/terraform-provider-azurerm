// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/subnets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Subnet within a Virtual Network.",
		Read:        dataSourceSubnetRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Subnet.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"virtual_network_name": {
					Description:  "The name of the Virtual Network this Subnet is located within.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"address_prefix": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"address_prefixes": {
					Description: "The address prefixes for the subnet.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"network_security_group_id": {
					Description: "The ID of the Network Security Group associated with the subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"route_table_id": {
					Description: "The ID of the Route Table associated with this subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_outbound_access_enabled": {
					Description: "Whether the default outbound access is enabled for the subnet.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"private_endpoint_network_policies": {
					Description: "Whether network policies are enabled for the Private Endpoint on the subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"private_link_service_network_policies_enabled": {
					Description: "Whether network policies are enabled for the Private Link Service on the subnet.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"service_endpoint": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"service": {
								Description: "The type of the Service Endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"network_identifier": {
								Description: "The ID of the network resource associated with the Service Endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceSubnetRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).Subnets
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewSubnetID(subscriptionId, d.Get("resource_group_name").(string), d.Get("virtual_network_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id, subnets.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.SubnetName)
	d.Set("virtual_network_name", id.VirtualNetworkName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("address_prefix", props.AddressPrefix)
			if props.AddressPrefixes == nil {
				if props.AddressPrefix != nil && len(*props.AddressPrefix) > 0 {
					d.Set("address_prefixes", []string{*props.AddressPrefix})
				} else {
					d.Set("address_prefixes", []string{})
				}
			} else {
				d.Set("address_prefixes", pluginsdk.FlattenSlice(props.AddressPrefixes))
			}

			defaultOutboundAccessEnabled := true
			if props.DefaultOutboundAccess != nil {
				defaultOutboundAccessEnabled = *props.DefaultOutboundAccess
			}
			d.Set("default_outbound_access_enabled", defaultOutboundAccessEnabled)

			d.Set("private_endpoint_network_policies", pointer.FromEnum(props.PrivateEndpointNetworkPolicies))
			d.Set("private_link_service_network_policies_enabled", flattenSubnetNetworkPolicy(string(*props.PrivateLinkServiceNetworkPolicies)))

			networkSecurityGroupId := ""
			if props.NetworkSecurityGroup != nil && props.NetworkSecurityGroup.Id != nil {
				networkSecurityGroupId = *props.NetworkSecurityGroup.Id
			}
			d.Set("network_security_group_id", networkSecurityGroupId)

			routeTableId := ""
			if props.RouteTable != nil && props.RouteTable.Id != nil {
				routeTableId = *props.RouteTable.Id
			}
			d.Set("route_table_id", routeTableId)

			if err := d.Set("service_endpoint", flattenSubnetServiceEndpoint(props.ServiceEndpoints)); err != nil {
				return fmt.Errorf("setting `service_endpoint`: %+v", err)
			}
		}
	}

	return nil
}
