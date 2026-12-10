// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Virtual Network.",
		Read:        dataSourceVnetRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Virtual Network.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"tags": commonschema.TagsDataSource(),

				"address_space": {
					Description: "The list of address spaces used by the Virtual Network.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"advertised_gateway_prefixes": {
					Description: "The list of CIDR prefixes that Azure gateways advertise to on-premises networks.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"dns_servers": {
					Description: "The list of DNS servers used by the Virtual Network.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"guid": {
					Description: "The GUID of the Virtual Network.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"subnets": {
					Description: "The list of name of the subnets that are attached to this Virtual Network.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"vnet_peerings": {
					Description: "A mapping of name - Virtual Network ID of the Virtual Network peerings.",
					Type:        pluginsdk.TypeMap,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
				"vnet_peerings_addresses": {
					Description: "A list of Virtual Network peerings IP addresses.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			}
		}),
	}
}

func dataSourceVnetRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).VirtualNetworks
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewVirtualNetworkID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id, virtualnetworks.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		if props := model.Properties; props != nil {
			d.Set("guid", props.ResourceGuid)

			advertisedGatewayPrefixes := make([]string, 0)
			if props.SummarizedGatewayPrefixes != nil {
				advertisedGatewayPrefixes = pointer.From(props.SummarizedGatewayPrefixes.AddressPrefixes)
			}
			if err := d.Set("advertised_gateway_prefixes", advertisedGatewayPrefixes); err != nil {
				return fmt.Errorf("setting `advertised_gateway_prefixes`: %+v", err)
			}

			if as := props.AddressSpace; as != nil {
				if err := d.Set("address_space", pluginsdk.FlattenSlice(as.AddressPrefixes)); err != nil {
					return fmt.Errorf("setting `address_space`: %+v", err)
				}
			}

			if options := props.DhcpOptions; options != nil {
				if err := d.Set("dns_servers", pluginsdk.FlattenSlice(options.DnsServers)); err != nil {
					return fmt.Errorf("setting `dns_servers`: %+v", err)
				}
			}

			if err := d.Set("subnets", flattenVnetSubnetsNames(props.Subnets)); err != nil {
				return fmt.Errorf("setting `subnets`: %+v", err)
			}

			if err := d.Set("vnet_peerings", flattenVnetPeerings(props.VirtualNetworkPeerings)); err != nil {
				return fmt.Errorf("setting `vnet_peerings`: %+v", err)
			}

			if err := d.Set("vnet_peerings_addresses", flattenVnetPeeringsdAddressList(props.VirtualNetworkPeerings)); err != nil {
				return fmt.Errorf("setting `vnet_peerings_addresses`: %+v", err)
			}
		}
		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}

func flattenVnetSubnetsNames(input *[]virtualnetworks.Subnet) []any {
	subnets := make([]any, 0)

	if mysubnets := input; mysubnets != nil {
		for _, subnet := range *mysubnets {
			if v := subnet.Name; v != nil {
				subnets = append(subnets, *v)
			}
		}
	}
	return subnets
}

func flattenVnetPeerings(input *[]virtualnetworks.VirtualNetworkPeering) map[string]any {
	output := make(map[string]any)

	if peerings := input; peerings != nil {
		for _, vnetPeering := range *peerings {
			if vnetPeering.Name == nil {
				continue
			}

			value := ""
			if props := vnetPeering.Properties; props != nil {
				if props.RemoteVirtualNetwork == nil || props.RemoteVirtualNetwork.Id == nil {
					continue
				}
				value = *props.RemoteVirtualNetwork.Id
			}
			key := *vnetPeering.Name
			output[key] = value
		}
	}

	return output
}

func flattenVnetPeeringsdAddressList(input *[]virtualnetworks.VirtualNetworkPeering) []string {
	var output []string
	if peerings := input; peerings != nil {
		for _, vnetPeering := range *peerings {
			if props := vnetPeering.Properties; props != nil {
				for _, addresses := range *props.RemoteVirtualNetworkAddressSpace.AddressPrefixes {
					if addresses != "" {
						output = append(output, addresses)
					}
				}
			}
		}
	}
	return output
}
