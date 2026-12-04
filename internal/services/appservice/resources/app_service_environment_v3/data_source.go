// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_environment_v3

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/web/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type AppServiceEnvironmentV3DataSourceModel struct {
	Name                               string                            `tfschema:"name"`
	ResourceGroup                      string                            `tfschema:"resource_group_name"`
	SubnetId                           string                            `tfschema:"subnet_id"`
	AllowNewPrivateEndpointConnections bool                              `tfschema:"allow_new_private_endpoint_connections"`
	ClusterSetting                     []ClusterSettingModel             `tfschema:"cluster_setting"`
	DedicatedHostCount                 int64                             `tfschema:"dedicated_host_count"`
	InternalLoadBalancingMode          string                            `tfschema:"internal_load_balancing_mode"`
	RemoteDebuggingEnabled             bool                              `tfschema:"remote_debugging_enabled"`
	ZoneRedundant                      bool                              `tfschema:"zone_redundant"`
	Tags                               map[string]string                 `tfschema:"tags"`
	DnsSuffix                          string                            `tfschema:"dns_suffix"`
	ExternalInboundIPAddresses         []string                          `tfschema:"external_inbound_ip_addresses"`
	InboundNetworkDependencies         []AppServiceV3InboundDependencies `tfschema:"inbound_network_dependencies,removedInNextMajorVersion"`
	InternalInboundIPAddresses         []string                          `tfschema:"internal_inbound_ip_addresses"`
	IpSSLAddressCount                  int64                             `tfschema:"ip_ssl_address_count"`
	LinuxOutboundIPAddresses           []string                          `tfschema:"linux_outbound_ip_addresses"`
	Location                           string                            `tfschema:"location"`
	PricingTier                        string                            `tfschema:"pricing_tier"`
	WindowsOutboundIPAddresses         []string                          `tfschema:"windows_outbound_ip_addresses"`
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this v3 App Service Environment.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.AppServiceEnvironmentName,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	schema := map[string]*pluginsdk.Schema{
		"allow_new_private_endpoint_connections": {
			Description: "Whether new Private Endpoint Connections are allowed.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"cluster_setting": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Cluster Setting.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"value": {
						Description: "The value for the Cluster Setting.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"dedicated_host_count": {
			Description: "The number of Dedicated Hosts used by this ASEv3.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"dns_suffix": {
			Description: "The DNS suffix for this App Service Environment V3.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"external_inbound_ip_addresses": {
			Description: "The external inbound IP addresses of the App Service Environment V3.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"internal_inbound_ip_addresses": {
			Description: "The internal inbound IP addresses of the App Service Environment V3.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"internal_load_balancing_mode": {
			Description: "The Internal Load Balancing Mode of this ASEv3.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"linux_outbound_ip_addresses": {
			Description: "The list of Outbound IP Addresses of Linux based Apps in this App Service Environment V3.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"location": {
			Description: "The location where the App Service Environment exists.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"pricing_tier": {
			Description: "Pricing tier for the front end instances.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"ip_ssl_address_count": {
			Description: "The number of IP SSL addresses reserved for the App Service Environment V3.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"remote_debugging_enabled": {
			Type:     pluginsdk.TypeBool,
			Computed: true,
		},

		"subnet_id": {
			Description: "The ID of the v3 App Service Environment Subnet.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"windows_outbound_ip_addresses": {
			Description: "Outbound addresses of Windows based Apps in this App Service Environment V3.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"zone_redundant": {
			Type:     pluginsdk.TypeBool,
			Computed: true,
		},

		"tags": commonschema.TagsDataSource(),
	}
	if !features.SixPointOh() {
		schema["inbound_network_dependencies"] = &pluginsdk.Schema{
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"description": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"ip_addresses": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"ports": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
			Deprecated: "The `inboundNetworkDependenciesEndpoints` API is not supported on App Service Environment v3 - the `inbound_network_dependencies` attribute has been deprecated and will be removed in v6.0 of the AzureRM Provider",
		}
	}
	return schema
}

func (r DataSource) ModelObject() any {
	return &AppServiceEnvironmentV3Model{}
}

func (r DataSource) ResourceType() string {
	return "azurerm_app_service_environment_v3"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing 3rd Generation (v3) App Service Environment."
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,

		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := appserviceclient.From(metadata.Client).AppServiceEnvironmentClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state AppServiceEnvironmentV3DataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding %+v", err)
			}

			id := commonids.NewAppServiceEnvironmentID(subscriptionId, state.ResourceGroup, state.Name)

			existing, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := existing.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				if props := model.Properties; props != nil {
					state.SubnetId = props.VirtualNetwork.Id
					state.InternalLoadBalancingMode = pointer.FromEnum(props.InternalLoadBalancingMode)
					state.DedicatedHostCount = pointer.From(props.DedicatedHostCount)
					state.PricingTier = pointer.From(props.MultiSize)
					state.ClusterSetting = flattenClusterSettingsModel(props.ClusterSettings)
					state.DnsSuffix = pointer.From(props.DnsSuffix)
					state.IpSSLAddressCount = pointer.From(props.IPsslAddressCount)
					state.ZoneRedundant = pointer.From(props.ZoneRedundant)
				}

				existingNetwork, err := client.GetAseV3NetworkingConfiguration(ctx, id)
				if err != nil {
					return fmt.Errorf("reading network configuration for %s: %+v", id, err)
				}

				if networkModel := existingNetwork.Model; networkModel != nil {
					if props := networkModel.Properties; props != nil {
						state.WindowsOutboundIPAddresses = pointer.From(props.WindowsOutboundIPAddresses)
						state.LinuxOutboundIPAddresses = pointer.From(props.LinuxOutboundIPAddresses)
						state.InternalInboundIPAddresses = pointer.From(props.InternalInboundIPAddresses)
						state.ExternalInboundIPAddresses = pointer.From(props.ExternalInboundIPAddresses)
						state.AllowNewPrivateEndpointConnections = pointer.From(props.AllowNewPrivateEndpointConnections)
						state.RemoteDebuggingEnabled = pointer.From(props.RemoteDebugEnabled)
					}
				}

				if !features.SixPointOh() {
					// The `inboundNetworkDependenciesEndpoints` API is not supported on App Service Environment v3 and
					// returns an error for `ASEV3` resources, so we log and continue rather than failing the Read.
					inboundNetworkDependencies, err := flattenInboundNetworkDependencies(ctx, client, &id)
					if err != nil {
						// azignore:AZR009 - logging the dependent network configuration retrieval error rather than failing the read
						metadata.Logger.Warnf("retrieving Inbound Network Dependencies for %s: %+v", id, err)
					} else {
						state.InboundNetworkDependencies = *inboundNetworkDependencies
					}
				}
				state.Tags = pointer.From(model.Tags)
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
