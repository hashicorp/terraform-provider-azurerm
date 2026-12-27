// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_server_configuration

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualwans"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	virtualwanclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/virtualwan/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type VPNServerConfigurationDataSourceModel struct {
	Name                               string                                    `tfschema:"name"`
	ResourceGroup                      string                                    `tfschema:"resource_group_name"`
	Location                           string                                    `tfschema:"location"`
	VpnAuthenticationTypes             []string                                  `tfschema:"vpn_authentication_types"`
	AzureActiveDirectoryAuthentication []AzureActiveDirectoryAuthenticationModel `tfschema:"azure_active_directory_authentication"`
	ClientRevokedCertificate           []ClientRevokedCertificateModel           `tfschema:"client_revoked_certificate"`
	ClientRootCertificate              []ClientRootCertificateModel              `tfschema:"client_root_certificate"`
	IpsecPolicy                        []IpsecPolicyModel                        `tfschema:"ipsec_policy"`
	Radius                             []RadiusModel                             `tfschema:"radius"`
	VpnProtocols                       []string                                  `tfschema:"vpn_protocols"`
	Tags                               map[string]string                         `tfschema:"tags"`
}

type AzureActiveDirectoryAuthenticationModel struct {
	Audience string `tfschema:"audience"`
	Issuer   string `tfschema:"issuer"`
	Tenant   string `tfschema:"tenant"`
}

type ClientRevokedCertificateModel struct {
	Name       string `tfschema:"name"`
	Thumbprint string `tfschema:"thumbprint"`
}

type ClientRootCertificateModel struct {
	Name           string `tfschema:"name"`
	PublicCertData string `tfschema:"public_cert_data"`
}

type IpsecPolicyModel struct {
	DhGroup             string `tfschema:"dh_group"`
	IkeEncryption       string `tfschema:"ike_encryption"`
	IkeIntegrity        string `tfschema:"ike_integrity"`
	IpsecEncryption     string `tfschema:"ipsec_encryption"`
	IpsecIntegrity      string `tfschema:"ipsec_integrity"`
	PfsGroup            string `tfschema:"pfs_group"`
	SaLifetimeSeconds   int64  `tfschema:"sa_lifetime_seconds"`
	SaDataSizeKilobytes int64  `tfschema:"sa_data_size_kilobytes"`
}

type RadiusModel struct {
	Server                []ServerModel                      `tfschema:"server"`
	ClientRootCertificate []RadiusClientRootCertificateModel `tfschema:"client_root_certificate"`
	ServerRootCertificate []ClientRootCertificateModel       `tfschema:"server_root_certificate"`
}

type ServerModel struct {
	Address string `tfschema:"address"`
	Secret  string `tfschema:"secret"`
	Score   int64  `tfschema:"score"`
}

type RadiusClientRootCertificateModel struct {
	Name       string `tfschema:"name"`
	Thumbprint string `tfschema:"thumbprint"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The Name of the VPN Server Configuration.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (d DataSource) ModelObject() any {
	return &DataSource{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_vpn_server_configuration"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing VPN Server Configuration."
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"vpn_authentication_types": {
			Description: "The list of Authentication Types applicable for the VPN Server Configuration.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"azure_active_directory_authentication": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"audience": {
						Description: "The Audience which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"issuer": {
						Description: "The Issuer which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"tenant": {
						Description: "The Tenant which should be used for authentication.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"client_revoked_certificate": {
			Type:     pluginsdk.TypeSet,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name used to uniquely identify this certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"thumbprint": {
						Description: "The Thumbprint of the Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"client_root_certificate": {
			Type:     pluginsdk.TypeSet,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"public_cert_data": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"ipsec_policy": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"dh_group": {
						Description: "The DH Group, used in IKE Phase 1.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ike_encryption": {
						Description: "The IKE encryption algorithm, used for IKE Phase 2.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ike_integrity": {
						Description: "The IKE encryption integrity algorithm, used for IKE Phase 2.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ipsec_encryption": {
						Description: "The IPSec encryption algorithm, used for IKE phase 1.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ipsec_integrity": {
						Description: "The IPSec integrity algorithm, used for IKE phase 1.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"pfs_group": {
						Description: "The Pfs Group, used in IKE Phase 2.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"sa_lifetime_seconds": {
						Description: "The IPSec Security Association lifetime in seconds for a Site-to-Site VPN tunnel.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},

					"sa_data_size_kilobytes": {
						Description: "The IPSec Security Association payload size in KB for a Site-to-Site VPN tunnel.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"radius": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"server": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"address": {
									Description: "The Address of the Radius Server.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"secret": {
									Description: "The Secret used to communicate with the Radius Server.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"score": {
									Description: "The Score of the Radius Server determines the priority of the server.",
									Type:        pluginsdk.TypeInt,
									Computed:    true,
								},
							},
						},
					},

					"client_root_certificate": {
						Type:     pluginsdk.TypeSet,
						Computed: true,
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

					"server_root_certificate": {
						Type:     pluginsdk.TypeSet,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description: "The name used to uniquely identify this certificate.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"public_cert_data": {
									Description: "The Public Key Data associated with the Certificate.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},
							},
						},
					},
				},
			},
		},

		"vpn_protocols": {
			Description: "The list of VPN Protocols to use for the VPN Server Configuration.",
			Type:        pluginsdk.TypeSet,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := virtualwanclient.From(metadata.Client).VirtualWANs
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var model VPNServerConfigurationDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}

			id := virtualwans.NewVpnServerConfigurationID(subscriptionId, model.ResourceGroup, model.Name)

			resp, err := client.VpnServerConfigurationsGet(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			m := VPNServerConfigurationDataSourceModel{
				Name:          id.VpnServerConfigurationName,
				ResourceGroup: id.ResourceGroupName,
			}

			if model := resp.Model; model != nil {
				m.Location = location.NormalizeNilable(model.Location)
				if tags := model.Tags; tags != nil {
					m.Tags = pointer.From(tags)
				}

				if props := resp.Model.Properties; props != nil {
					m.AzureActiveDirectoryAuthentication = dataSourceFlattenVpnServerConfigurationAADAuthentication(props.AadAuthenticationParameters)
					m.ClientRootCertificate = dataSourceFlattenVpnServerConfigurationClientRootCertificates(props.VpnClientRootCertificates)
					m.ClientRevokedCertificate = dataSourceFlattenVpnServerConfigurationClientRevokedCertificates(props.VpnClientRevokedCertificates)
					m.IpsecPolicy = dataSourceFlattenVpnServerConfigurationIPSecPolicies(props.VpnClientIPsecPolicies)
					m.Radius = dataSourceFlattenVpnServerConfigurationRadius(props)
					m.VpnAuthenticationTypes = dataSourceFlattenVpnServerConfigurationVpnAuthenticationTypes(props.VpnAuthenticationTypes)
					m.VpnProtocols = dataSourceFlattenVpnServerConfigurationVPNProtocols(props.VpnProtocols)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&m)
		},
	}
}

func dataSourceFlattenVpnServerConfigurationAADAuthentication(input *virtualwans.AadAuthenticationParameters) []AzureActiveDirectoryAuthenticationModel {
	if input == nil {
		return []AzureActiveDirectoryAuthenticationModel{}
	}

	return []AzureActiveDirectoryAuthenticationModel{
		{
			Audience: pointer.From(input.AadAudience),
			Issuer:   pointer.From(input.AadIssuer),
			Tenant:   pointer.From(input.AadTenant),
		},
	}
}

func dataSourceFlattenVpnServerConfigurationClientRootCertificates(input *[]virtualwans.VpnServerConfigVpnClientRootCertificate) []ClientRootCertificateModel {
	if input == nil {
		return []ClientRootCertificateModel{}
	}

	output := make([]ClientRootCertificateModel, 0)

	for _, v := range *input {
		if v.Name == nil {
			continue
		}
		output = append(output, ClientRootCertificateModel{
			Name:           pointer.From(v.Name),
			PublicCertData: pointer.From(v.PublicCertData),
		})
	}

	return output
}

func dataSourceFlattenVpnServerConfigurationClientRevokedCertificates(input *[]virtualwans.VpnServerConfigVpnClientRevokedCertificate) []ClientRevokedCertificateModel {
	if input == nil {
		return []ClientRevokedCertificateModel{}
	}

	output := make([]ClientRevokedCertificateModel, 0)
	for _, v := range *input {
		if v.Name == nil {
			continue
		}

		output = append(output, ClientRevokedCertificateModel{
			Name:       pointer.From(v.Name),
			Thumbprint: pointer.From(v.Thumbprint),
		})
	}
	return output
}

func dataSourceFlattenVpnServerConfigurationIPSecPolicies(input *[]virtualwans.IPsecPolicy) []IpsecPolicyModel {
	if input == nil {
		return []IpsecPolicyModel{}
	}

	output := make([]IpsecPolicyModel, 0)
	for _, v := range *input {
		output = append(output, IpsecPolicyModel{
			DhGroup:             string(v.DhGroup),
			IkeEncryption:       string(v.IPsecEncryption),
			IkeIntegrity:        string(v.IPsecIntegrity),
			IpsecEncryption:     string(v.IkeEncryption),
			IpsecIntegrity:      string(v.IkeIntegrity),
			PfsGroup:            string(v.PfsGroup),
			SaLifetimeSeconds:   v.SaDataSizeKilobytes,
			SaDataSizeKilobytes: v.SaLifeTimeSeconds,
		})
	}
	return output
}

func dataSourceFlattenVpnServerConfigurationRadius(input *virtualwans.VpnServerConfigurationProperties) []RadiusModel {
	if input == nil || (input.RadiusServerAddress == nil && (input.RadiusServers == nil || len(*input.RadiusServers) == 0)) {
		return []RadiusModel{}
	}

	clientRootCertificates := make([]RadiusClientRootCertificateModel, 0)
	if input.RadiusClientRootCertificates != nil {
		for _, v := range *input.RadiusClientRootCertificates {
			if v.Name == nil {
				continue
			}
			clientRootCertificates = append(clientRootCertificates, RadiusClientRootCertificateModel{
				Name:       pointer.From(v.Name),
				Thumbprint: pointer.From(v.Thumbprint),
			})
		}
	}

	serverRootCertificates := make([]ClientRootCertificateModel, 0)
	if input.RadiusServerRootCertificates != nil {
		for _, v := range *input.RadiusServerRootCertificates {
			if v.Name == nil {
				continue
			}

			serverRootCertificates = append(serverRootCertificates, ClientRootCertificateModel{
				Name:           pointer.From(v.Name),
				PublicCertData: pointer.From(v.PublicCertData),
			})
		}
	}

	servers := make([]ServerModel, 0)
	if input.RadiusServers != nil && len(*input.RadiusServers) > 0 {
		for _, v := range *input.RadiusServers {
			servers = append(servers, ServerModel{
				Address: v.RadiusServerAddress,
				Secret:  pointer.From(v.RadiusServerSecret),
				Score:   pointer.From(v.RadiusServerScore),
			})
		}
	}

	return []RadiusModel{
		{
			Server:                servers,
			ClientRootCertificate: clientRootCertificates,
			ServerRootCertificate: serverRootCertificates,
		},
	}
}

func dataSourceFlattenVpnServerConfigurationVpnAuthenticationTypes(input *[]virtualwans.VpnAuthenticationType) []string {
	if input == nil {
		return []string{}
	}

	output := make([]string, 0)

	for _, v := range *input {
		output = append(output, string(v))
	}

	return output
}

func dataSourceFlattenVpnServerConfigurationVPNProtocols(input *[]virtualwans.VpnGatewayTunnelingProtocol) []string {
	if input == nil {
		return []string{}
	}

	output := make([]string, 0)

	for _, v := range *input {
		output = append(output, string(v))
	}

	return output
}
