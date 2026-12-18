// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bastion_host

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/bastionhosts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Bastion Host.",
		Read:        dataSourceBastionHostRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Bastion Host.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.BastionHostName,
				},

				"copy_paste_enabled": {
					Description: "Whether the copy/paste feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"file_copy_enabled": {
					Description: "Whether the file copy feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"ip_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the IP configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"subnet_id": {
								Description: "Reference to the subnet in which this Bastion Host has been created.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"public_ip_address_id": {
								Description: "Reference to a Public IP Address associated to this Bastion Host.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"ip_connect_enabled": {
					Description: "Whether the IP connect feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"private_only_enabled": {
					Description: "Whether Private-Only deployment is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"scale_units": {
					Description: "The number of scale units provisioned for the Bastion Host.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"shareable_link_enabled": {
					Description: "Whether the shareable link feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"sku": {
					Description: "The SKU of the Bastion Host.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tunneling_enabled": {
					Description: "Whether the tunneling feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"session_recording_enabled": {
					Description: "Whether the session recording feature is enabled for the Bastion Host.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"dns_name": {
					Description: "The FQDN for the Bastion Host.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"tags": commonschema.TagsDataSource(),

				"zones": commonschema.ZonesMultipleComputed(),
			}
		}),
	}
}

func dataSourceBastionHostRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).BastionHostsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := bastionhosts.NewBastionHostID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if model := resp.Model; model != nil {
		if loc := model.Location; loc != nil {
			d.Set("location", location.Normalize(*loc))
		}

		skuName := ""
		if sku := model.Sku; sku != nil && sku.Name != nil {
			skuName = string(*sku.Name)
		}
		d.Set("sku", skuName)
		d.Set("zones", zones.FlattenUntyped(model.Zones))

		if props := model.Properties; props != nil {
			d.Set("dns_name", props.DnsName)
			d.Set("scale_units", props.ScaleUnits)
			d.Set("file_copy_enabled", props.EnableFileCopy)
			d.Set("ip_connect_enabled", props.EnableIPConnect)
			d.Set("shareable_link_enabled", props.EnableShareableLink)
			d.Set("tunneling_enabled", props.EnableTunneling)
			d.Set("session_recording_enabled", props.EnableSessionRecording)
			d.Set("private_only_enabled", props.EnablePrivateOnlyBastion)

			copyPasteEnabled := true
			if props.DisableCopyPaste != nil {
				copyPasteEnabled = !*props.DisableCopyPaste
			}
			d.Set("copy_paste_enabled", copyPasteEnabled)

			if ipConfigs := props.IPConfigurations; ipConfigs != nil {
				if err := d.Set("ip_configuration", flattenBastionHostIPConfiguration(ipConfigs)); err != nil {
					return fmt.Errorf("flattening `ip_configuration`: %+v", err)
				}
			}
		}

		d.SetId(id.ID())

		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}
