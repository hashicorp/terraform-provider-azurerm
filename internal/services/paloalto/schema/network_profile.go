// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package schema

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkvirtualappliances"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/go-azure-sdk/resource-manager/paloaltonetworks/2025-10-08/firewallresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type NetworkProfileVnet struct {
	// Required
	PublicIPIDs []string `tfschema:"public_ip_address_ids"`

	// Optional
	EgressNatIPIDs                   []string            `tfschema:"egress_nat_ip_address_ids"`
	PrivateSourceNatRulesDestination []string            `tfschema:"private_source_nat_rules_destination"`
	TrustedRanges                    []string            `tfschema:"trusted_address_ranges"`
	VnetConfiguration                []VnetConfiguration `tfschema:"vnet_configuration"`

	// Computed
	PublicIPs   []string `tfschema:"public_ip_addresses"`
	EgressNatIP []string `tfschema:"egress_nat_ip_addresses"`
}

type NetworkProfileVHub struct {
	VHubID      string   `tfschema:"virtual_hub_id"`
	PublicIPIDs []string `tfschema:"public_ip_address_ids"`

	// Optional
	EgressNatIPIDs                   []string `tfschema:"egress_nat_ip_address_ids"`
	PrivateSourceNatRulesDestination []string `tfschema:"private_source_nat_rules_destination"`
	TrustedRanges                    []string `tfschema:"trusted_address_ranges"`

	// Computed
	PublicIPs       []string `tfschema:"public_ip_addresses"`
	EgressNatIP     []string `tfschema:"egress_nat_ip_addresses"`
	IpOfTrust       string   `tfschema:"ip_of_trust_for_user_defined_routes"`
	TrustedSubnet   string   `tfschema:"trusted_subnet_id"`
	UnTrustedSubnet string   `tfschema:"untrusted_subnet_id"`
	ApplianceID     string   `tfschema:"network_virtual_appliance_id"`
}

func VnetNetworkProfileSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"public_ip_address_ids": {
					Description: "A list of Azure Public IP Address IDs.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MinItems:    1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: commonids.ValidatePublicIPAddressID,
					},
				},

				"private_source_nat_rules_destination": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MinItems: 1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.IsIPv4Address,
					},
				},

				"egress_nat_ip_address_ids": {
					Description: "A list of Azure Public IP Address IDs to be used for egress (source) network address translation.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					MinItems:    1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: commonids.ValidatePublicIPAddressID,
					},
				},

				"trusted_address_ranges": {
					Description: "A list of trusted addresses or address ranges.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
						ValidateFunc: validation.Any(
							validation.IsCIDR,
							validation.IsIPv4Address,
						),
					},
				},

				"vnet_configuration": VnetConfigurationSchema(),

				// Computed

				"public_ip_addresses": {
					Description: "A list of public IPs associated with this Next Generation Firewall.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"egress_nat_ip_addresses": {
					Description: "A list of Egress NAT IP addresses.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func ExpandNetworkProfileVnet(input []NetworkProfileVnet) firewallresources.NetworkProfile {
	result := firewallresources.NetworkProfile{
		EnableEgressNat: firewallresources.EgressNatDISABLED,
		NetworkType:     firewallresources.NetworkTypeVNET,
		TrustedRanges:   &[]string{},
	}

	if len(input) == 0 {
		return result
	}

	profile := input[0]

	if len(profile.PublicIPIDs) > 0 {
		ipIDs := make([]firewallresources.IPAddress, 0)
		for _, v := range profile.PublicIPIDs {
			ipIDs = append(ipIDs, firewallresources.IPAddress{
				ResourceId: pointer.To(v),
			})
		}
		result.PublicIPs = ipIDs
	}

	if len(profile.EgressNatIPIDs) > 0 {
		result.EnableEgressNat = firewallresources.EgressNatENABLED
		egressNatIPs := make([]firewallresources.IPAddress, 0)
		for _, v := range profile.EgressNatIPIDs {
			egressNatIPs = append(egressNatIPs, firewallresources.IPAddress{
				ResourceId: pointer.To(v),
			})
		}
		result.EgressNatIP = pointer.To(egressNatIPs)
	}

	if len(profile.TrustedRanges) > 0 {
		result.TrustedRanges = pointer.To(profile.TrustedRanges)
	}

	if len(profile.PrivateSourceNatRulesDestination) > 0 {
		result.PrivateSourceNatRulesDestination = pointer.To(profile.PrivateSourceNatRulesDestination)
	}

	vnet := profile.VnetConfiguration[0]
	result.VnetConfiguration = &firewallresources.VnetConfiguration{
		TrustSubnet: firewallresources.IPAddressSpace{
			ResourceId: pointer.To(vnet.TrustedSubnetID),
		},
		UnTrustSubnet: firewallresources.IPAddressSpace{
			ResourceId: pointer.To(vnet.UntrustedSubnetID),
		},
		Vnet: firewallresources.IPAddressSpace{
			ResourceId: pointer.To(vnet.VNetID),
		},
	}

	return result
}

func FlattenNetworkProfileVnet(input firewallresources.NetworkProfile) []NetworkProfileVnet {
	result := NetworkProfileVnet{}

	publicIPIDs := make([]string, 0)
	publicIPs := make([]string, 0)
	for _, v := range input.PublicIPs {
		if id := pointer.From(v.ResourceId); id != "" {
			publicIPIDs = append(publicIPIDs, id)
		}
		if ip := pointer.From(v.Address); ip != "" {
			publicIPs = append(publicIPs, ip)
		}
	}
	result.PublicIPIDs = publicIPIDs
	result.PublicIPs = publicIPs

	egressIds := make([]string, 0)
	egressIPs := make([]string, 0)
	if input.EgressNatIP != nil {
		for _, v := range *input.EgressNatIP {
			if id := pointer.From(v.ResourceId); id != "" {
				egressIds = append(egressIds, id)
			}
			if ip := pointer.From(v.Address); ip != "" {
				egressIPs = append(egressIPs, ip)
			}
		}
	}
	result.EgressNatIPIDs = egressIds
	result.EgressNatIP = egressIPs

	trustedRanges := make([]string, 0)
	if v := input.TrustedRanges; v != nil {
		trustedRanges = pointer.From(v)
	}
	result.TrustedRanges = trustedRanges

	privateSourceNatRulesDestination := make([]string, 0)
	if v := input.PrivateSourceNatRulesDestination; v != nil {
		privateSourceNatRulesDestination = pointer.From(v)
	}
	result.PrivateSourceNatRulesDestination = privateSourceNatRulesDestination

	if v := input.VnetConfiguration; v != nil {
		vNet := VnetConfiguration{}

		vNet.VNetID = pointer.From(v.Vnet.ResourceId)
		vNet.TrustedSubnetID = pointer.From(v.TrustSubnet.ResourceId)
		vNet.UntrustedSubnetID = pointer.From(v.UnTrustSubnet.ResourceId)

		if v.IPOfTrustSubnetForUdr != nil {
			vNet.IpOfTrust = pointer.From(v.IPOfTrustSubnetForUdr.Address)
		}

		result.VnetConfiguration = []VnetConfiguration{vNet}
	}

	return []NetworkProfileVnet{result}
}

func VHubNetworkProfileSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"virtual_hub_id": {
					Description:  "The ID of the Virtual Hub to deploy the Next Generation Firewall in.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: virtualwans.ValidateVirtualHubID,
				},

				"network_virtual_appliance_id": {
					Description:  "The ID of the Palo Alto Network Virtual Appliance in the VHub.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: networkvirtualappliances.ValidateNetworkVirtualApplianceID,
				},

				"public_ip_address_ids": {
					Description: "A list of Public IP Address IDs to use for the Next Generation Firewall.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MinItems:    1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: commonids.ValidatePublicIPAddressID,
					},
				},

				"egress_nat_ip_address_ids": {
					Description: "A list of Public IP Address IDs to use for egress NAT.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					MinItems:    1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: commonids.ValidatePublicIPAddressID,
					},
				},

				"private_source_nat_rules_destination": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MinItems: 1,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.IsIPv4Address,
					},
				},

				"trusted_address_ranges": {
					Description: "A list of trusted addresses or address ranges.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
						ValidateFunc: validation.Any(
							validation.IsCIDR,
							validation.IsIPv4Address,
						),
					},
				},

				"trusted_subnet_id": {
					Description: "The ID of trusted subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"untrusted_subnet_id": {
					Description: "The ID of untrusted subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ip_of_trust_for_user_defined_routes": {
					Description: "The IP of trusted subnet for UDR.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"public_ip_addresses": {
					Description: "A list of public IPs associated with this Next Generation Firewall.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"egress_nat_ip_addresses": {
					Description: "A list of Egress NAT IP addresses.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func ExpandNetworkProfileVHub(input []NetworkProfileVHub) firewallresources.NetworkProfile {
	result := firewallresources.NetworkProfile{
		EnableEgressNat: firewallresources.EgressNatDISABLED,
		EgressNatIP:     &[]firewallresources.IPAddress{},
		TrustedRanges:   &[]string{},
	}
	if len(input) == 0 {
		return result
	}

	profile := input[0]

	if len(profile.PublicIPIDs) > 0 {
		ipIDs := make([]firewallresources.IPAddress, 0)
		for _, v := range profile.PublicIPIDs {
			ipIDs = append(ipIDs, firewallresources.IPAddress{
				ResourceId: pointer.To(v),
			})
		}
		result.PublicIPs = ipIDs
	}

	if len(profile.EgressNatIPIDs) > 0 {
		result.EnableEgressNat = firewallresources.EgressNatENABLED
		egressNatIPs := make([]firewallresources.IPAddress, 0)
		for _, v := range profile.EgressNatIPIDs {
			egressNatIPs = append(egressNatIPs, firewallresources.IPAddress{
				ResourceId: pointer.To(v),
			})
		}

		result.EgressNatIP = pointer.To(egressNatIPs)
	}

	if len(profile.PrivateSourceNatRulesDestination) > 0 {
		result.PrivateSourceNatRulesDestination = pointer.To(profile.PrivateSourceNatRulesDestination)
	}

	if len(profile.TrustedRanges) > 0 {
		result.TrustedRanges = pointer.To(profile.TrustedRanges)
	}

	result.NetworkType = firewallresources.NetworkTypeVWAN

	result.VwanConfiguration = &firewallresources.VwanConfiguration{
		VHub: firewallresources.IPAddressSpace{
			ResourceId: pointer.To(profile.VHubID),
		},
		NetworkVirtualApplianceId: pointer.To(profile.ApplianceID),
	}

	return result
}

func FlattenNetworkProfileVHub(input firewallresources.NetworkProfile) (*NetworkProfileVHub, error) {
	result := NetworkProfileVHub{}

	publicIPIDs := make([]string, 0)
	publicIPs := make([]string, 0)
	for _, v := range input.PublicIPs {
		if id := pointer.From(v.ResourceId); id != "" {
			publicIPIDs = append(publicIPIDs, id)
		}
		if ip := pointer.From(v.Address); ip != "" {
			publicIPs = append(publicIPs, ip)
		}
	}
	result.PublicIPIDs = publicIPIDs
	result.PublicIPs = publicIPs

	egressIds := make([]string, 0)
	egressIPs := make([]string, 0)
	if input.EgressNatIP != nil {
		for _, v := range *input.EgressNatIP {
			if id := pointer.From(v.ResourceId); id != "" {
				egressIds = append(egressIds, id)
			}
			if ip := pointer.From(v.Address); ip != "" {
				egressIPs = append(egressIPs, ip)
			}
		}
	}
	result.EgressNatIPIDs = egressIds
	result.EgressNatIP = egressIPs

	privateSourceNatRulesDestination := make([]string, 0)
	if v := input.PrivateSourceNatRulesDestination; v != nil {
		privateSourceNatRulesDestination = pointer.From(v)
	}
	result.PrivateSourceNatRulesDestination = privateSourceNatRulesDestination

	trustedRanges := make([]string, 0)
	if v := input.TrustedRanges; v != nil {
		trustedRanges = pointer.From(v)
	}
	result.TrustedRanges = trustedRanges

	if v := input.VwanConfiguration; v != nil {
		result.VHubID = pointer.From(v.VHub.ResourceId)
		// The API may return the static segments lowercased so we'll need to parse it insensitively and set the normalized result into state.
		applianceID, err := networkvirtualappliances.ParseNetworkVirtualApplianceIDInsensitively(pointer.From(v.NetworkVirtualApplianceId))
		if err != nil {
			return nil, err
		}
		result.ApplianceID = applianceID.ID()

		if v.TrustSubnet != nil {
			result.TrustedSubnet = pointer.From(v.TrustSubnet.ResourceId)
		}

		if v.UnTrustSubnet != nil {
			result.UnTrustedSubnet = pointer.From(v.UnTrustSubnet.ResourceId)
		}

		if v.IPOfTrustSubnetForUdr != nil {
			result.IpOfTrust = pointer.From(v.IPOfTrustSubnetForUdr.Address)
		}
	}

	return pointer.To(result), nil
}
