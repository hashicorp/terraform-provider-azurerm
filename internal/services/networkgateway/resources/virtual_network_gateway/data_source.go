// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_gateway

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkgateways"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkgatewayclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/networkgateway/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Virtual Network Gateway.",
		Read:        dataSourceVirtualNetworkGatewayRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Virtual Network Gateway.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"type": {
					Description: "The type of the Virtual Network Gateway.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"vpn_type": {
					Description: "The routing type of the Virtual Network Gateway.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"bgp_enabled": {
					Description: "Whether BGP (Border Gateway Protocol) will be enabled for this Virtual Network Gateway.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"private_ip_address_enabled": {
					Description: "Whether a private IP will be used for this gateway for connections.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"active_active": {
					Description: "Whether this is an Active-Active Gateway.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"sku": {
					Description: "Configuration of the size and capacity of the Virtual Network Gateway.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"generation": {
					Description: "The Generation of the Virtual Network Gateway.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ip_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The resource ID of the IP configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "A user-defined name of the IP configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_ip_address_allocation": {
								Description: "How the private IP address of the gateway's virtual interface is assigned.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"subnet_id": {
								Description: "The ID of the gateway subnet of a Virtual Network in which the Virtual Network Gateway will be created. It is mandatory that the associated subnet is named `GatewaySubnet`. Therefore, each Virtual Network can contain at most a single Virtual Network Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_ip_address": {
								Description: "The Private IP Address associated with the Virtual Network Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"public_ip_address_id": {
								Description: "The ID of the Public IP Address associated with the Virtual Network Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"vpn_client_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"address_space": {
								Description: "The address space out of which IP addresses for VPN clients will be taken. You can provide more than one address space, e.g. in CIDR notation.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"aad_tenant": {
								Description: "AzureAD Tenant URL. This setting is incompatible with the use of `root_certificate` and `revoked_certificate`, `radius_server_address`, and `radius_server_secret`.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"aad_audience": {
								Description: "The client ID of the Azure VPN application. See [Create an Active Directory (AD) tenant for P2S OpenVPN protocol connections](https://learn.microsoft.com/azure/vpn-gateway/openvpn-azure-ad-tenant-multi-app) for values. This setting is incompatible with the use of `root_certificate` and `revoked_certificate`, `radius_server_address`, and `radius_server_secret`.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"aad_issuer": {
								Description: "The STS URL for your tenant. This setting is incompatible with the use of `root_certificate` and `revoked_certificate`, `radius_server_address`, and `radius_server_secret`.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"root_certificate": {
								Description: "These root certificates are used to sign the client certificate used by the VPN clients to connect to the gateway. This setting is incompatible with the use of `aad_tenant`, `aad_audience`, `aad_issuer`, `radius_server_address`, and `radius_server_secret`.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The user-defined name of the root certificate.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"public_cert_data": {
											Description: "The public certificate of the root certificate authority. The certificate must be provided in Base-64 encoded X.509 format (PEM).",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},

							"revoked_certificate": {
								Description: "This setting is incompatible with the use of `aad_tenant`, `aad_audience`, `aad_issuer`, `radius_server_address`, and `radius_server_secret`.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},

										"thumbprint": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},
									},
								},
							},

							"radius_server_address": {
								Description: "The address of the Radius server. This setting is incompatible with the use of `aad_tenant`, `aad_audience`, `aad_issuer`, `root_certificate` and `revoked_certificate`.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"radius_server_secret": {
								Description: "The secret used by the Radius server. This setting is incompatible with the use of `aad_tenant`, `aad_audience`, `aad_issuer`, `root_certificate` and `revoked_certificate`.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"vpn_client_protocols": {
								Description: "List of the protocols supported by the VPN client.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"bgp_settings": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"asn": {
								Description: "The Autonomous System Number (ASN) to use as part of the BGP.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"peering_address": {
								Description: "The BGP peer IP address of the Virtual Network Gateway. This address is needed to configure the created gateway as a BGP Peer on the on-premises VPN devices.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"peer_weight": {
								Description: "The weight added to routes which have been learned through BGP peering.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"custom_route": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"address_prefixes": {
								Description: "A list of address blocks reserved for this Virtual Network in CIDR notation.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"default_local_network_gateway_id": {
					Description: "The ID of the Local Network Gateway through which outbound Internet traffic from the Virtual Network in which the gateway is created will be routed (*forced tunneling*). Refer to the [Azure documentation on forced tunneling](https://learn.microsoft.com/azure/vpn-gateway/vpn-gateway-forced-tunneling-rm).",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceVirtualNetworkGatewayRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkgatewayclient.From(meta).VirtualNetworkGateways
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := virtualnetworkgateways.NewVirtualNetworkGatewayID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.VirtualNetworkGatewayName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		props := model.Properties
		d.Set("type", pointer.FromEnum(props.GatewayType))
		d.Set("bgp_enabled", props.EnableBgp)
		d.Set("private_ip_address_enabled", props.EnablePrivateIPAddress)
		d.Set("active_active", props.ActiveActive)
		d.Set("generation", pointer.FromEnum(props.VpnGatewayGeneration))

		if props.VpnType != nil {
			d.Set("vpn_type", pointer.FromEnum(props.VpnType))
		}

		if props.GatewayDefaultSite != nil {
			d.Set("default_local_network_gateway_id", props.GatewayDefaultSite.Id)
		}

		if props.Sku != nil {
			d.Set("sku", pointer.FromEnum(props.Sku.Name))
		}

		if err := d.Set("ip_configuration", flattenVirtualNetworkGatewayDataSourceIPConfigurations(props.IPConfigurations)); err != nil {
			return fmt.Errorf("setting `ip_configuration`: %+v", err)
		}

		if err := d.Set("vpn_client_configuration", flattenVirtualNetworkGatewayDataSourceVpnClientConfig(props.VpnClientConfiguration)); err != nil {
			return fmt.Errorf("setting `vpn_client_configuration`: %+v", err)
		}

		if err := d.Set("bgp_settings", flattenVirtualNetworkGatewayDataSourceBgpSettings(props.BgpSettings)); err != nil {
			return fmt.Errorf("setting `bgp_settings`: %+v", err)
		}

		if err := d.Set("custom_route", flattenVirtualNetworkGatewayAddressSpace(props.CustomRoutes)); err != nil {
			return fmt.Errorf("setting `custom_route`: %+v", err)
		}
		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}

func flattenVirtualNetworkGatewayDataSourceIPConfigurations(ipConfigs *[]virtualnetworkgateways.VirtualNetworkGatewayIPConfiguration) []any {
	flat := make([]any, 0)

	if ipConfigs != nil {
		for _, cfg := range *ipConfigs {
			props := cfg.Properties
			v := make(map[string]any)
			v["private_ip_address"] = pointer.From(props.PrivateIPAddress)

			if id := cfg.Id; id != nil {
				v["id"] = *id
			}

			if name := cfg.Name; name != nil {
				v["name"] = *name
			}
			v["private_ip_address_allocation"] = pointer.FromEnum(props.PrivateIPAllocationMethod)

			if subnet := props.Subnet; subnet != nil {
				if id := subnet.Id; id != nil {
					v["subnet_id"] = *id
				}
			}

			if pip := props.PublicIPAddress; pip != nil {
				if id := pip.Id; id != nil {
					v["public_ip_address_id"] = *id
				}
			}

			flat = append(flat, v)
		}
	}

	return flat
}

func flattenVirtualNetworkGatewayDataSourceVpnClientConfig(cfg *virtualnetworkgateways.VpnClientConfiguration) []any {
	if cfg == nil {
		return []any{}
	}

	flat := make(map[string]any)

	if pool := cfg.VpnClientAddressPool; pool != nil {
		flat["address_space"] = pluginsdk.FlattenSlice(pool.AddressPrefixes)
	} else {
		flat["address_space"] = []any{}
	}

	rootCerts := make([]any, 0)
	if certs := cfg.VpnClientRootCertificates; certs != nil {
		for _, cert := range *certs {
			if cert.Name == nil {
				continue
			}
			v := map[string]any{
				"name":             *cert.Name,
				"public_cert_data": cert.Properties.PublicCertData,
			}
			rootCerts = append(rootCerts, v)
		}
	}
	flat["root_certificate"] = rootCerts

	revokedCerts := make([]any, 0)
	if certs := cfg.VpnClientRevokedCertificates; certs != nil {
		for _, cert := range *certs {
			if cert.Name == nil || cert.Properties == nil || cert.Properties.Thumbprint == nil {
				continue
			}
			v := map[string]any{
				"name":       *cert.Name,
				"thumbprint": *cert.Properties.Thumbprint,
			}
			revokedCerts = append(revokedCerts, v)
		}
	}
	flat["revoked_certificate"] = revokedCerts

	vpnClientProtocols := make([]any, 0)
	if vpnProtocols := cfg.VpnClientProtocols; vpnProtocols != nil {
		for _, protocol := range *vpnProtocols {
			vpnClientProtocols = append(vpnClientProtocols, string(protocol))
		}
	}
	flat["vpn_client_protocols"] = vpnClientProtocols

	if v := cfg.RadiusServerAddress; v != nil {
		flat["radius_server_address"] = *v
	}

	if v := cfg.RadiusServerSecret; v != nil {
		flat["radius_server_secret"] = *v
	}

	return []any{flat}
}

func flattenVirtualNetworkGatewayDataSourceBgpSettings(settings *virtualnetworkgateways.BgpSettings) []any {
	output := make([]any, 0)

	if settings != nil {
		flat := make(map[string]any)

		if asn := settings.Asn; asn != nil {
			flat["asn"] = int(*asn)
		}
		if address := settings.BgpPeeringAddress; address != nil {
			flat["peering_address"] = *address
		}
		if weight := settings.PeerWeight; weight != nil {
			flat["peer_weight"] = int(*weight)
		}

		output = append(output, flat)
	}

	return output
}
