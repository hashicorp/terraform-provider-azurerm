// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nat_gateway

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/natgateways"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing NAT Gateway.",
		Read:        dataSourceNatGatewayRead,
		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description:  "The Name of the NAT Gateway.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.NatGatewayName,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			"location": commonschema.LocationComputed(),

			"idle_timeout_in_minutes": {
				Description: "The idle timeout in minutes which is used for the NAT Gateway.",
				Type:        pluginsdk.TypeInt,
				Computed:    true,
			},

			"public_ip_address_ids": {
				Description: "A list of existing Public IP Address resource IDs which the NAT Gateway is using.",
				Type:        pluginsdk.TypeList,
				Optional:    true,
				Computed:    true, // azignore:AZS007 - pre-existing violation
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"public_ip_prefix_ids": {
				Description: "A list of existing Public IP Prefix resource IDs which the NAT Gateway is using.",
				Type:        pluginsdk.TypeList,
				Optional:    true,
				Computed:    true, // azignore:AZS007 - pre-existing violation
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"public_ipv6_address_ids": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"public_ipv6_prefix_ids": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"resource_guid": {
				Description: "The Resource GUID of the NAT Gateway.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"sku_name": {
				Description: "The SKU used by the NAT Gateway.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"source_virtual_network_id": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},

			"zones": commonschema.ZonesMultipleComputed(),

			"tags": commonschema.TagsDataSource(),
		},
	}
}

func dataSourceNatGatewayRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).NatGateways
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := natgateways.NewNatGatewayID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, natgateways.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}
	d.SetId(id.ID())

	d.Set("name", id.NatGatewayName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		sku := ""
		if model.Sku != nil {
			sku = pointer.FromEnum(model.Sku.Name)
		}
		d.Set("sku_name", sku)
		d.Set("zones", zones.FlattenUntyped(model.Zones))
		if props := model.Properties; props != nil {
			d.Set("idle_timeout_in_minutes", props.IdleTimeoutInMinutes)
			d.Set("resource_guid", props.ResourceGuid)
			sourceVirtualNetworkId := ""
			if props.SourceVirtualNetwork != nil && props.SourceVirtualNetwork.Id != nil {
				vnetId, err := commonids.ParseVirtualNetworkIDInsensitively(*props.SourceVirtualNetwork.Id)
				if err != nil {
					return err
				}
				sourceVirtualNetworkId = vnetId.ID()
			}
			d.Set("source_virtual_network_id", sourceVirtualNetworkId)

			if err := d.Set("public_ip_address_ids", flattenNetworkSubResourceID(props.PublicIPAddresses)); err != nil {
				return fmt.Errorf("setting `public_ip_address_ids`: %+v", err)
			}

			if err := d.Set("public_ipv6_address_ids", flattenNetworkSubResourceID(props.PublicIPAddressesV6)); err != nil {
				return fmt.Errorf("setting `public_ipv6_address_ids`: %+v", err)
			}

			if err := d.Set("public_ip_prefix_ids", flattenNetworkSubResourceID(props.PublicIPPrefixes)); err != nil {
				return fmt.Errorf("setting `public_ip_prefix_ids`: %+v", err)
			}

			if err := d.Set("public_ipv6_prefix_ids", flattenNetworkSubResourceID(props.PublicIPPrefixesV6)); err != nil {
				return fmt.Errorf("setting `public_ipv6_prefix_ids`: %+v", err)
			}
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}

func flattenNetworkSubResourceID(input *[]natgateways.SubResource) []any {
	results := make([]any, 0)
	if input == nil {
		return results
	}

	for _, item := range *input {
		if item.Id != nil {
			results = append(results, *item.Id)
		}
	}

	return results
}
