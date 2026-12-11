// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package linux_web_app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2025-05-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

type LinuxWebAppDataSourceModel struct {
	Name                                    string                                     `tfschema:"name"`
	ResourceGroup                           string                                     `tfschema:"resource_group_name"`
	Location                                string                                     `tfschema:"location"`
	ServicePlanId                           string                                     `tfschema:"service_plan_id"`
	AppSettings                             map[string]string                          `tfschema:"app_settings"`
	AuthSettings                            []helpers.AuthSettings                     `tfschema:"auth_settings"`
	AuthV2Settings                          []helpers.AuthV2Settings                   `tfschema:"auth_settings_v2"`
	Availability                            string                                     `tfschema:"availability"`
	Backup                                  []helpers.Backup                           `tfschema:"backup"`
	ClientAffinityEnabled                   bool                                       `tfschema:"client_affinity_enabled"`
	ClientCertEnabled                       bool                                       `tfschema:"client_certificate_enabled"`
	ClientCertMode                          string                                     `tfschema:"client_certificate_mode"`
	ClientCertExclusionPaths                string                                     `tfschema:"client_certificate_exclusion_paths"`
	Enabled                                 bool                                       `tfschema:"enabled"`
	HttpsOnly                               bool                                       `tfschema:"https_only"`
	KeyVaultReferenceIdentityID             string                                     `tfschema:"key_vault_reference_identity_id"`
	LogsConfig                              []helpers.LogsConfig                       `tfschema:"logs"`
	MetaData                                map[string]string                          `tfschema:"app_metadata"`
	SiteConfig                              []helpers.SiteConfigLinux                  `tfschema:"site_config"`
	StickySettings                          []helpers.StickySettings                   `tfschema:"sticky_settings"`
	StorageAccounts                         []helpers.StorageAccount                   `tfschema:"storage_account"`
	ConnectionStrings                       []helpers.ConnectionString                 `tfschema:"connection_string"`
	Tags                                    map[string]string                          `tfschema:"tags"`
	CustomDomainVerificationId              string                                     `tfschema:"custom_domain_verification_id"`
	HostingEnvId                            string                                     `tfschema:"hosting_environment_id"`
	DefaultHostname                         string                                     `tfschema:"default_hostname"`
	Kind                                    string                                     `tfschema:"kind"`
	Identity                                []identity.ModelSystemAssignedUserAssigned `tfschema:"identity"`
	OutboundIPAddresses                     string                                     `tfschema:"outbound_ip_addresses"`
	OutboundIPAddressList                   []string                                   `tfschema:"outbound_ip_address_list"`
	PossibleOutboundIPAddresses             string                                     `tfschema:"possible_outbound_ip_addresses"`
	PossibleOutboundIPAddressList           []string                                   `tfschema:"possible_outbound_ip_address_list"`
	PublicNetworkAccess                     bool                                       `tfschema:"public_network_access_enabled"`
	Usage                                   string                                     `tfschema:"usage"`
	PublishingDeployBasicAuthEnabled        bool                                       `tfschema:"webdeploy_publish_basic_authentication_enabled"`
	PublishingFTPBasicAuthEnabled           bool                                       `tfschema:"ftp_publish_basic_authentication_enabled"`
	SiteCredentials                         []helpers.SiteCredential                   `tfschema:"site_credential"`
	VirtualNetworkBackupRestoreEnabled      bool                                       `tfschema:"virtual_network_backup_restore_enabled"`
	VirtualNetworkApplicationTrafficEnabled bool                                       `tfschema:"virtual_network_application_traffic_enabled"`
	VirtualNetworkSubnetID                  string                                     `tfschema:"virtual_network_subnet_id"`
	VirtualNetworkImagePullEnabled          bool                                       `tfschema:"virtual_network_image_pull_enabled"`
}

var _ sdk.DataSource = DataSource{}

func (r DataSource) ModelObject() any {
	return &LinuxWebAppDataSourceModel{}
}

func (r DataSource) ResourceType() string {
	return "azurerm_linux_web_app"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing Linux Web App."
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Linux Web App.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.WebAppName,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"app_metadata": {
			Type:     pluginsdk.TypeMap,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"app_settings": {
			Type:     pluginsdk.TypeMap,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"availability": {
			Description: "The current availability state.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"auth_settings": helpers.AuthSettingsSchemaComputed(),

		"auth_settings_v2": helpers.AuthV2SettingsComputedSchema(),

		"backup": helpers.BackupSchemaComputed(),

		"client_affinity_enabled": {
			Description: "Whether Client Affinity is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"client_certificate_enabled": {
			Description: "Whether Client Certificates are enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"client_certificate_mode": {
			Description: "The Client Certificate mode.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"client_certificate_exclusion_paths": {
			Description: "Paths to exclude when using client certificates, separated by `;`.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"connection_string": helpers.ConnectionStringSchemaComputed(),

		"custom_domain_verification_id": {
			Description: "The identifier used by App Service to perform domain ownership verification via DNS TXT record.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"default_hostname": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"hosting_environment_id": {
			Description: "The ID of the App Service Environment used by App Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"enabled": {
			Description: "Whether the Linux Web App is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"https_only": {
			Description: "Whether the Linux Web App requires HTTPS connections.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

		"key_vault_reference_identity_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"kind": {
			Description: "The Kind value for this Linux Web App.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"logs": helpers.LogsConfigSchemaComputed(),

		"outbound_ip_addresses": {
			Description: "A comma separated list of outbound IP addresses - such as `52.23.25.3,52.143.43.12`.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"outbound_ip_address_list": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"possible_outbound_ip_addresses": {
			Description: "A comma separated list of outbound IP addresses - such as `52.23.25.3,52.143.43.12,52.143.43.17` - not all of which are necessarily in use. Superset of `outbound_ip_addresses`.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"possible_outbound_ip_address_list": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"usage": {
			Description: "The current usage state.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"public_network_access_enabled": {
			Description: "Whether Public Network Access is enabled for this Linux Web App.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"site_credential": helpers.SiteCredentialSchema(),

		"webdeploy_publish_basic_authentication_enabled": {
			Description: "Whether the default WebDeploy Basic Authentication publishing credentials are enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"ftp_publish_basic_authentication_enabled": {
			Description: "Whether the default FTP Basic Authentication publishing credentials are enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"service_plan_id": {
			Description: "The ID of the Service Plan that this Linux Web App exists in.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"site_config": SiteConfigSchemaLinuxComputed(),

		"storage_account": helpers.StorageAccountSchemaComputed(),

		"sticky_settings": helpers.StickySettingsComputedSchema(),

		"tags": commonschema.TagsDataSource(),

		"virtual_network_backup_restore_enabled": {
			Description: "Whether backup and restore operations over the linked Virtual Network are enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"virtual_network_application_traffic_enabled": {
			Type:     pluginsdk.TypeBool,
			Computed: true,
		},

		"virtual_network_subnet_id": {
			Description: "The subnet ID which the Linux Web App is VNet Integrated with.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"virtual_network_image_pull_enabled": {
			Description: "Whether image pull traffic is routed through the Virtual Network integration.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := appserviceclient.From(metadata.Client).WebAppsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var webApp LinuxWebAppDataSourceModel
			if err := metadata.Decode(&webApp); err != nil {
				return err
			}

			baseID := commonids.NewAppServiceID(subscriptionId, webApp.ResourceGroup, webApp.Name)
			id, err := commonids.ParseWebAppID(baseID.ID())
			if err != nil {
				return err
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("the Linux %s was not found", *id)
				}
				return fmt.Errorf("retrieving Linux %s: %+v", id, err)
			}

			webAppSiteConfig, err := client.GetConfiguration(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Site Config for Linux %s: %+v", id, err)
			}

			auth, err := client.GetAuthSettings(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Auth Settings for Linux %s: %+v", id, err)
			}

			var authV2 webapps.SiteAuthSettingsV2
			authV2Resp, err := client.GetAuthSettingsV2(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading authV2 settings for Linux %s: %+v", id, err)
			}
			authV2 = *authV2Resp.Model

			backup, err := client.GetBackupConfiguration(ctx, *id)
			if err != nil {
				if !response.WasNotFound(backup.HttpResponse) {
					return fmt.Errorf("reading Backup Settings for Linux %s: %+v", id, err)
				}
			}

			logsConfig, err := client.GetDiagnosticLogsConfiguration(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Diagnostic Logs information for Linux %s: %+v", id, err)
			}

			appSettings, err := client.ListApplicationSettings(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading App Settings for Linux %s: %+v", id, err)
			}

			storageAccounts, err := client.ListAzureStorageAccounts(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Storage Account information for Linux %s: %+v", id, err)
			}

			connectionStrings, err := client.ListConnectionStrings(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Connection String information for Linux %s: %+v", id, err)
			}

			stickySettings, err := client.ListSlotConfigurationNames(ctx, *id)
			if err != nil {
				return fmt.Errorf("reading Sticky Settings for Linux %s: %+v", id, err)
			}

			siteCredentials, err := helpers.ListPublishingCredentials(ctx, client, *id)
			if err != nil {
				return fmt.Errorf("listing Site Publishing Credential information for %s: %+v", id, err)
			}

			basicAuthFTP := true
			if basicAuthFTPResp, err := client.GetFtpAllowed(ctx, *id); err != nil && basicAuthFTPResp.Model != nil {
				return fmt.Errorf("retrieving state of FTP Basic Auth for %s: %+v", id, err)
			} else if csmProps := basicAuthFTPResp.Model.Properties; csmProps != nil {
				basicAuthFTP = csmProps.Allow
			}

			basicAuthWebDeploy := true
			if basicAuthWebDeployResp, err := client.GetScmAllowed(ctx, *id); err != nil && basicAuthWebDeployResp.Model != nil {
				return fmt.Errorf("retrieving state of WebDeploy Basic Auth for %s: %+v", id, err)
			} else if csmProps := basicAuthWebDeployResp.Model.Properties; csmProps != nil {
				basicAuthWebDeploy = csmProps.Allow
			}

			webApp.PublishingFTPBasicAuthEnabled = basicAuthFTP
			webApp.PublishingDeployBasicAuthEnabled = basicAuthWebDeploy
			webApp.AuthSettings = helpers.FlattenAuthSettings(auth.Model)
			webApp.AuthV2Settings = helpers.FlattenAuthV2Settings(authV2)
			webApp.Backup = helpers.FlattenBackupConfig(backup.Model)
			webApp.LogsConfig = helpers.FlattenLogsConfig(logsConfig.Model)
			webApp.StorageAccounts = helpers.FlattenStorageAccounts(storageAccounts.Model)
			webApp.ConnectionStrings = helpers.FlattenConnectionStrings(connectionStrings.Model)
			webApp.StickySettings = helpers.FlattenStickySettings(stickySettings.Model.Properties)
			webApp.SiteCredentials = helpers.FlattenSiteCredentials(siteCredentials)

			if model := existing.Model; model != nil {
				webApp.AppSettings = helpers.FlattenWebStringDictionary(appSettings.Model)
				webApp.Kind = pointer.From(model.Kind)
				webApp.Location = location.Normalize(model.Location)
				webApp.Tags = pointer.From(model.Tags)
				if props := model.Properties; props != nil {
					webApp.Availability = pointer.FromEnum(props.AvailabilityState)
					webApp.ClientAffinityEnabled = pointer.From(props.ClientAffinityEnabled)
					webApp.ClientCertEnabled = pointer.From(props.ClientCertEnabled)
					webApp.ClientCertMode = pointer.FromEnum(props.ClientCertMode)
					webApp.ClientCertExclusionPaths = pointer.From(props.ClientCertExclusionPaths)
					webApp.CustomDomainVerificationId = pointer.From(props.CustomDomainVerificationId)
					webApp.DefaultHostname = pointer.From(props.DefaultHostName)

					if props.Enabled != nil {
						webApp.Enabled = *props.Enabled
					}
					if props.HTTPSOnly != nil {
						webApp.HttpsOnly = *props.HTTPSOnly
					}
					servicePlanId, err := commonids.ParseAppServicePlanIDInsensitively(pointer.From(props.ServerFarmId))
					if err != nil {
						return err
					}
					webApp.ServicePlanId = servicePlanId.ID()
					webApp.OutboundIPAddresses = pointer.From(props.OutboundIPAddresses)
					webApp.OutboundIPAddressList = strings.Split(webApp.OutboundIPAddresses, ",")
					webApp.PossibleOutboundIPAddresses = pointer.From(props.PossibleOutboundIPAddresses)
					webApp.PossibleOutboundIPAddressList = strings.Split(webApp.PossibleOutboundIPAddresses, ",")
					webApp.Usage = pointer.FromEnum(props.UsageState)
					if hostingEnv := props.HostingEnvironmentProfile; hostingEnv != nil {
						webApp.HostingEnvId = pointer.From(hostingEnv.Id)
					}

					if props.OutboundVnetRouting != nil {
						webApp.VirtualNetworkBackupRestoreEnabled = pointer.From(props.OutboundVnetRouting.BackupRestoreTraffic)
						webApp.VirtualNetworkApplicationTrafficEnabled = pointer.From(props.OutboundVnetRouting.ApplicationTraffic)
						webApp.VirtualNetworkImagePullEnabled = pointer.From(props.OutboundVnetRouting.ImagePullTraffic)
					}

					if subnetId := pointer.From(props.VirtualNetworkSubnetId); subnetId != "" {
						webApp.VirtualNetworkSubnetID = subnetId
					}
					webApp.PublicNetworkAccess = !strings.EqualFold(pointer.From(props.PublicNetworkAccess), helpers.PublicNetworkAccessDisabled)
				}

				siteConfig := helpers.SiteConfigLinux{}
				siteConfig.Flatten(webAppSiteConfig.Model.Properties)
				siteConfig.SetHealthCheckEvictionTime(webApp.AppSettings)

				if helpers.FxStringHasPrefix(siteConfig.LinuxFxVersion, helpers.FxStringPrefixDocker) {
					siteConfig.DecodeDockerAppStack(webApp.AppSettings)
				}

				webApp.SiteConfig = []helpers.SiteConfigLinux{siteConfig}

				// Filter out all settings we've consumed above
				webApp.AppSettings = helpers.FilterManagedAppSettings(webApp.AppSettings)
				flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMapToModel(model.Identity)
				if err != nil {
					return fmt.Errorf("flattening `identity`: %+v", err)
				}
				webApp.Identity = pointer.From(flattenedIdentity)

				metadata.SetID(id)

				if err := metadata.Encode(&webApp); err != nil {
					return fmt.Errorf("encoding: %+v", err)
				}
			}

			return nil
		},
	}
}
