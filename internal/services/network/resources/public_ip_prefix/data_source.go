// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package public_ip_prefix

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/customipprefixes"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipprefixes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Public IP Prefix.",
		Read:        dataSourcePublicIpPrefixRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the public IP prefix.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"custom_ip_prefix_id": {
					Description: "The Custom IP Prefix ID associated with the Public IP Prefix.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ip_version": {
					Description: "The IP Version in use.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku": {
					Description: "The SKU of the Public IP Prefix.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku_tier": {
					Description: "The SKU Tier of the Public IP.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"prefix_length": {
					Description: "The number of bits of the prefix.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"ip_prefix": {
					Description: "The Public IP address range, in CIDR notation.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"zones": commonschema.ZonesMultipleComputed(),

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourcePublicIpPrefixRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).PublicIPPrefixes
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := publicipprefixes.NewPublicIPPrefixID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id, publicipprefixes.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		d.Set("zones", zones.FlattenUntyped(model.Zones))

		if sku := model.Sku; sku != nil {
			d.Set("sku", pointer.FromEnum(sku.Name))
			d.Set("sku_tier", pointer.FromEnum(sku.Tier))
		}
		if props := model.Properties; props != nil {
			d.Set("prefix_length", props.PrefixLength)
			d.Set("ip_prefix", props.IPPrefix)
			d.Set("ip_version", pointer.FromEnum(props.PublicIPAddressVersion))

			customIpPrefixId := ""
			if props.CustomIPPrefix != nil {
				id, err := customipprefixes.ParseCustomIPPrefixID(pointer.From(props.CustomIPPrefix.Id))
				if err != nil {
					return err
				}
				customIpPrefixId = id.ID()
			}
			d.Set("custom_ip_prefix_id", customIpPrefixId)
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
