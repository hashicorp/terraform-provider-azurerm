// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_server_configuration

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func vpnServerConfigurationSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this VPN Server Configuration.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"vpn_authentication_types": {
			Description: "A list of Authentication Types applicable for this VPN Server Configuration.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForVpnAuthenticationType(), false),
			},
		},

		// Optional
		"azure_active_directory_authentication": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"audience": {
						Description: "The Audience which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"issuer": {
						Description: "The Issuer which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"tenant": {
						Description: "The Tenant which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"client_revoked_certificate": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "A name used to uniquely identify this certificate.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"thumbprint": {
						Description: "The Thumbprint of the Certificate.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"client_root_certificate": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"public_cert_data": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"ipsec_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"dh_group": {
						Description:  "The DH Group, used in IKE Phase 1.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForDhGroup(), false),
					},

					"ike_encryption": {
						Description:  "The IKE encryption algorithm, used for IKE Phase 2.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIkeEncryption(), false),
					},

					"ike_integrity": {
						Description:  "The IKE encryption integrity algorithm, used for IKE Phase 2.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIkeIntegrity(), false),
					},

					"ipsec_encryption": {
						Description:  "The IPSec encryption algorithm, used for IKE phase 1.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIPsecEncryption(), false),
					},

					"ipsec_integrity": {
						Description:  "The IPSec integrity algorithm, used for IKE phase 1.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForIPsecIntegrity(), false),
					},

					"pfs_group": {
						Description:  "The Pfs Group, used in IKE Phase 2.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForPfsGroup(), false),
					},

					"sa_lifetime_seconds": {
						Description: "The IPSec Security Association lifetime in seconds for a Site-to-Site VPN tunnel.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},

					"sa_data_size_kilobytes": {
						Description: "The IPSec Security Association payload size in KB for a Site-to-Site VPN tunnel.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},
				},
			},
		},

		"radius": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"server": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"address": {
									Description:  "The Address of the Radius Server.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"secret": {
									Description:  "The Secret used to communicate with the Radius Server.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									Sensitive:    true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"score": {
									Description:  "The Score of the Radius Server determines the priority of the server. Ranges from 1 to 30.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 30),
								},
							},
						},
					},

					"client_root_certificate": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"thumbprint": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
							},
						},
					},

					"server_root_certificate": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description: "A name used to uniquely identify this certificate.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},

								"public_cert_data": {
									Description: "The Public Key Data associated with the Certificate.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
							},
						},
					},
				},
			},
		},

		"vpn_protocols": {
			Description: "A list of VPN Protocols to use for this Server Configuration.",
			Type:        pluginsdk.TypeSet,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringInSlice(virtualwans.PossibleValuesForVpnGatewayTunnelingProtocol(), false),
			},
		},

		"tags": commonschema.Tags(),
	}
}
