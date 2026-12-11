// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_gateway

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	virtualwanclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing VPN Gateway within a Virtual Hub.",
		Read:        dataSourceVPNGatewayRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The Name of the VPN Gateway.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"virtual_hub_id": {
					Description: "The ID of the Virtual Hub within which this VPN Gateway has been created.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"bgp_settings": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"asn": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"peer_weight": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"bgp_peering_address": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"instance_0_bgp_peering_address": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"custom_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"ip_configuration_id": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},

										"default_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"tunnel_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
									},
								},
							},

							"instance_1_bgp_peering_address": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"custom_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"ip_configuration_id": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},

										"default_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"tunnel_ips": {
											Type:     pluginsdk.TypeList,
											Computed: true,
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

				"ip_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The identifier of the IP configuration for the VPN Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_ip_address": {
								Description: "The private IP address of this IP configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"public_ip_address": {
								Description: "The public IP address of this IP configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"scale_unit": {
					Description: "The Scale Unit of this VPN Gateway.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceVPNGatewayRead(d *pluginsdk.ResourceData, meta any) error {
	client := virtualwanclient.From(meta).VirtualWANs
	ctx, cancel := timeouts.ForRead(meta, d)
	subscriptionId := account.From(meta).SubscriptionId
	defer cancel()

	id := virtualwans.NewVpnGatewayID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.VpnGatewaysGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.VpnGatewayName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		if props := model.Properties; props != nil {
			if err := d.Set("bgp_settings", dataSourceFlattenVPNGatewayBGPSettings(props.BgpSettings)); err != nil {
				return fmt.Errorf("setting `bgp_settings`: %+v", err)
			}

			if err := d.Set("ip_configuration", dataSourceFlattenVPNGatewayIpConfiguration(props.IPConfigurations)); err != nil {
				return fmt.Errorf("setting `ip_configuration`: %+v", err)
			}

			scaleUnit := 0
			if props.VpnGatewayScaleUnit != nil {
				scaleUnit = int(*props.VpnGatewayScaleUnit)
			}
			d.Set("scale_unit", scaleUnit)

			virtualHubId := ""
			if props.VirtualHub != nil && props.VirtualHub.Id != nil {
				virtualHubId = *props.VirtualHub.Id
			}
			d.Set("virtual_hub_id", virtualHubId)

			if err := tags.FlattenAndSet(d, model.Tags); err != nil {
				return err
			}
		}
	}

	return nil
}

func dataSourceFlattenVPNGatewayBGPSettings(input *virtualwans.BgpSettings) []any {
	if input == nil {
		return []any{}
	}

	asn := 0
	if input.Asn != nil {
		asn = int(*input.Asn)
	}

	peerWeight := 0
	if input.PeerWeight != nil {
		peerWeight = int(*input.PeerWeight)
	}

	var instance0BgpPeeringAddress, instance1BgpPeeringAddress []any
	if input.BgpPeeringAddresses != nil && len(*input.BgpPeeringAddresses) > 0 {
		instance0BgpPeeringAddress = dataSourceFlattenVPNGatewayIPConfigurationBgpPeeringAddress((*input.BgpPeeringAddresses)[0])
	}
	if input.BgpPeeringAddresses != nil && len(*input.BgpPeeringAddresses) > 1 {
		instance1BgpPeeringAddress = dataSourceFlattenVPNGatewayIPConfigurationBgpPeeringAddress((*input.BgpPeeringAddresses)[1])
	}

	return []any{
		map[string]any{
			"asn":                            asn,
			"bgp_peering_address":            pointer.From(input.BgpPeeringAddress),
			"instance_0_bgp_peering_address": instance0BgpPeeringAddress,
			"instance_1_bgp_peering_address": instance1BgpPeeringAddress,
			"peer_weight":                    peerWeight,
		},
	}
}

func dataSourceFlattenVPNGatewayIPConfigurationBgpPeeringAddress(input virtualwans.IPConfigurationBgpPeeringAddress) []any {
	return []any{
		map[string]any{
			"ip_configuration_id": pointer.From(input.IPconfigurationId),
			"custom_ips":          pluginsdk.FlattenSlice(input.CustomBgpIPAddresses),
			"default_ips":         pluginsdk.FlattenSlice(input.DefaultBgpIPAddresses),
			"tunnel_ips":          pluginsdk.FlattenSlice(input.TunnelIPAddresses),
		},
	}
}

func dataSourceFlattenVPNGatewayIpConfiguration(input *[]virtualwans.VpnGatewayIPConfiguration) []any {
	result := make([]any, 0)
	if input == nil {
		return result
	}

	for _, item := range *input {
		result = append(result, map[string]any{
			"id":                 pointer.From(item.Id),
			"private_ip_address": pointer.From(item.PrivateIPAddress),
			"public_ip_address":  pointer.From(item.PublicIPAddress),
		})
	}

	return result
}
