// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_site

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func vpnSiteSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this VPN Site.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.VpnSiteName(),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"virtual_wan_id": {
			Description:  "The ID of the Virtual Wan where this VPN site resides in.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVirtualWANID,
		},

		"address_cidrs": {
			Description: "A list of IP address CIDRs that are located on your on-premises site. Traffic destined for these address spaces is routed to your local site.",
			Type:        pluginsdk.TypeSet,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.IsCIDR,
			},
		},

		"device_vendor": {
			Description:  "The name of the VPN device vendor.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"device_model": {
			Description:  "The model of the VPN device.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"link": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name which should be used for this VPN Site Link.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"provider_name": {
						Description:  "The name of the physical link at the VPN Site. Example: `ATT`, `Verizon`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"speed_in_mbps": {
						Description:  "The speed of the VPN device at the branch location in unit of mbps.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      0,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"ip_address": {
						Description:  "The IP address of this VPN Site Link.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.IsIPAddress,
					},
					"fqdn": {
						Description:  "The FQDN of this VPN Site Link.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"bgp": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"asn": {
									Description:  "The BGP speaker's ASN.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntAtLeast(1),
								},
								"peering_address": {
									Description:  "The BGP peering IP address.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.IsIPAddress,
								},
							},
						},
					},
					"id": {
						Description: "The ID of the VPN Site Link.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"o365_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"traffic_category": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"allow_endpoint_enabled": {
									Description: "Whether allow endpoint is enabled. The `Allow` endpoint is required for connectivity to specific O365 services and features, but are not as sensitive to network performance and latency as other endpoint types.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"default_endpoint_enabled": {
									Description: "Whether default endpoint is enabled. The `Default` endpoint represents O365 services and dependencies that do not require any optimization, and can be treated by customer networks as normal Internet bound traffic.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"optimize_endpoint_enabled": {
									Description: "Whether optimize endpoint is enabled. The `Optimize` endpoint is required for connectivity to every O365 service and represents the O365 scenario that is the most sensitive to network performance, latency, and availability.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},
							},
						},
					},
				},
			},
		},

		"tags": commonschema.Tags(),
	}
}
