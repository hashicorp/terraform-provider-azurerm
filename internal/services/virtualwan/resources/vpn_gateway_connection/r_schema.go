// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_gateway_connection

import (
	"math"

	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func vpnGatewayConnectionSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this VPN Gateway Connection.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"vpn_gateway_id": {
			Description:  "The ID of the VPN Gateway that this VPN Gateway Connection belongs to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVpnGatewayID,
		},

		"remote_vpn_site_id": {
			Description:  "The ID of the remote VPN Site, which will connect to the VPN Gateway.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: virtualwans.ValidateVpnSiteID,
		},

		"internet_security_enabled": {
			Description: "Whether Internet Security is enabled for this VPN Connection.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"routing": {
			Description: "If this is not specified, there will be a default Route Table created implicitly.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			// Note: O+C because the service will create a route table for the user if this is not specified.
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"associated_route_table": {
						Description:  "The ID of the Route Table associated with this VPN Connection.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: virtualwans.ValidateHubRouteTableID,
					},

					"inbound_route_map_id": {
						Description:  "The resource ID of the Route Map associated with this Routing Configuration for inbound learned routes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: virtualwans.ValidateRouteMapID,
					},

					"outbound_route_map_id": {
						Description:  "The resource ID of the Route Map associated with this Routing Configuration for outbound advertised routes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: virtualwans.ValidateRouteMapID,
					},

					"propagated_route_table": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"route_table_ids": {
									Description: "A list of Route Table IDs to be associated with this VPN Gateway Connection.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: virtualwans.ValidateHubRouteTableID,
									},
								},

								"labels": {
									Description: "A list of labels to assign to this Route Table.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
							},
						},
					},
				},
			},
		},

		"vpn_link": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name which should be used for this VPN Link Connection.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"vpn_site_link_id": {
						Description: "The ID of the connected VPN Site Link.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						// The vpn site link associated with one link connection can not be updated
						ForceNew:     true,
						ValidateFunc: virtualwans.ValidateVpnSiteLinkID,
					},

					"dpd_timeout_seconds": {
						Description:  "The dead peer detection timeout of this connection in seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(9, 3600),
					},

					"egress_nat_rule_ids": {
						Description: "A list of the egress NAT Rule IDs.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: virtualwans.ValidateNatRuleID,
						},
					},

					"ingress_nat_rule_ids": {
						Description: "A list of the ingress NAT Rule IDs.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: virtualwans.ValidateNatRuleID,
						},
					},

					"connection_mode": {
						Description:  "The connection mode of this VPN Link.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(virtualwans.VpnLinkConnectionModeDefault),
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForVpnLinkConnectionMode(), false),
					},

					"route_weight": {
						Description:  "Routing weight for this VPN Link Connection.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      0,
						ValidateFunc: validation.IntAtLeast(0),
					},

					"protocol": {
						Description:  "The protocol used for this VPN Link Connection.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(virtualwans.VirtualNetworkGatewayConnectionProtocolIKEvTwo),
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForVirtualNetworkGatewayConnectionProtocol(), false),
					},

					"bandwidth_mbps": {
						Description:  "The expected connection bandwidth in MBPS.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      10,
						ValidateFunc: validation.IntAtLeast(1),
					},

					"shared_key": {
						Description:   "SharedKey for this VPN Link Connection.",
						Type:          pluginsdk.TypeString,
						Optional:      true,
						Sensitive:     true,
						ValidateFunc:  validation.StringIsNotEmpty,
						ConflictsWith: []string{"vpn_link.0.shared_key_wo"},
					},

					"shared_key_wo": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						WriteOnly:    true,
						ValidateFunc: validation.StringIsNotEmpty,
						RequiredWith: []string{"vpn_link.0.shared_key_wo_version"},
					},

					"shared_key_wo_version": {
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntAtLeast(1),
						RequiredWith: []string{"vpn_link.0.shared_key_wo"},
					},

					"bgp_enabled": {
						Description: "Whether the BGP should be enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						ForceNew:    true,
						Default:     false,
					},

					"ipsec_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MinItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"sa_lifetime_sec": {
									Description:  "The IPSec Security Association (also called Quick Mode or Phase 2 SA) lifetime in seconds for the site to site VPN tunnel.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(300, 172799),
								},
								"sa_data_size_kb": {
									Description:  "The IPSec Security Association (also called Quick Mode or Phase 2 SA) payload size in KB for the site to site VPN tunnel.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(0, math.MaxInt32),
								},
								"encryption_algorithm": {
									Description:  "The IPSec encryption algorithm (IKE phase 1).",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIPsecEncryption(), false),
								},
								"integrity_algorithm": {
									Description:  "The IPSec integrity algorithm (IKE phase 1).",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIPsecIntegrity(), false),
								},

								"ike_encryption_algorithm": {
									Description:  "The IKE encryption algorithm (IKE phase 2).",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIkeEncryption(), false),
								},

								"ike_integrity_algorithm": {
									Description:  "The IKE integrity algorithm (IKE phase 2).",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIkeIntegrity(), false),
								},

								"dh_group": {
									Description:  "The DH Group used in IKE Phase 1 for initial SA.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForDhGroup(), false),
								},

								"pfs_group": {
									Description:  "The Pfs Group used in IKE Phase 2 for the new child SA.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForPfsGroup(), false),
								},
							},
						},
					},

					"ratelimit_enabled": {
						Description: "Whether the rate limit should be enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"local_azure_ip_address_enabled": {
						Description: "Whether to use local Azure IP to initiate connection.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"policy_based_traffic_selector_enabled": {
						Description: "Whether to enable policy-based traffic selectors.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"custom_bgp_address": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"ip_address": {
									Description:  "The custom BGP IP address which belongs to the IP Configuration.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.IsIPv4Address,
								},

								"ip_configuration_id": {
									Description:  "The ID of the IP Configuration which belongs to the VPN Gateway.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							},
						},
					},
				},
			},
		},

		"traffic_selector_policy": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"local_address_ranges": {
						Description: "A list of local address spaces in CIDR format for this VPN Gateway Connection.",
						Type:        pluginsdk.TypeSet,
						Required:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsCIDR,
						},
					},

					"remote_address_ranges": {
						Description: "A list of remote address spaces in CIDR format for this VPN Gateway Connection.",
						Type:        pluginsdk.TypeSet,
						Required:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsCIDR,
						},
					},
				},
			},
		},
	}
}
