// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package windows_web_app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/api"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2025-05-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type SiteConfigWindows struct {
	AlwaysOn                      bool                              `tfschema:"always_on"`
	ApiManagementConfigId         string                            `tfschema:"api_management_api_id"`
	ApiDefinition                 string                            `tfschema:"api_definition_url"`
	AppCommandLine                string                            `tfschema:"app_command_line"`
	AutoHealSettings              []helpers.AutoHealSettingWindows  `tfschema:"auto_heal_setting"`
	UseManagedIdentityACR         bool                              `tfschema:"container_registry_use_managed_identity"`
	ContainerRegistryUserMSI      string                            `tfschema:"container_registry_managed_identity_client_id"`
	DefaultDocuments              []string                          `tfschema:"default_documents"`
	Http2Enabled                  bool                              `tfschema:"http2_enabled"`
	IpRestriction                 []helpers.IpRestriction           `tfschema:"ip_restriction"`
	IpRestrictionDefaultAction    string                            `tfschema:"ip_restriction_default_action"`
	ScmUseMainIpRestriction       bool                              `tfschema:"scm_use_main_ip_restriction"`
	ScmIpRestriction              []helpers.IpRestriction           `tfschema:"scm_ip_restriction"`
	ScmIpRestrictionDefaultAction string                            `tfschema:"scm_ip_restriction_default_action"`
	LoadBalancing                 string                            `tfschema:"load_balancing_mode"`
	LocalMysql                    bool                              `tfschema:"local_mysql_enabled"`
	ManagedPipelineMode           string                            `tfschema:"managed_pipeline_mode"`
	RemoteDebugging               bool                              `tfschema:"remote_debugging_enabled"`
	RemoteDebuggingVersion        string                            `tfschema:"remote_debugging_version"`
	ScmType                       string                            `tfschema:"scm_type"`
	Use32BitWorker                bool                              `tfschema:"use_32_bit_worker"`
	WebSockets                    bool                              `tfschema:"websockets_enabled"`
	FtpsState                     string                            `tfschema:"ftps_state"`
	HealthCheckPath               string                            `tfschema:"health_check_path"`
	HealthCheckEvictionTime       int64                             `tfschema:"health_check_eviction_time_in_min"`
	WorkerCount                   int64                             `tfschema:"worker_count"`
	ApplicationStack              []helpers.ApplicationStackWindows `tfschema:"application_stack"`
	HandlerMapping                []helpers.HandlerMappings         `tfschema:"handler_mapping"`
	VirtualApplications           []helpers.VirtualApplication      `tfschema:"virtual_application"`
	MinTlsVersion                 string                            `tfschema:"minimum_tls_version"`
	ScmMinTlsVersion              string                            `tfschema:"scm_minimum_tls_version"`
	MinTlsCipherSuite             string                            `tfschema:"minimum_tls_cipher_suite"`
	Cors                          []helpers.CorsSetting             `tfschema:"cors"`
	DetailedErrorLogging          bool                              `tfschema:"detailed_error_logging_enabled"`
	WindowsFxVersion              string                            `tfschema:"windows_fx_version"`
	VnetRouteAllEnabled           bool                              `tfschema:"vnet_route_all_enabled,removedInNextMajorVersion"`
	// TODO new properties / blocks
	// SiteLimits []SiteLimitsSettings `tfschema:"site_limits"` // TODO - ASE related for limiting App resource consumption
	// PushSettings - Supported in SDK, but blocked by manual step needed for connecting app to notification hub.
}

func SiteConfigSchemaWindows() *pluginsdk.Schema {
	s := &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"always_on": {
					Description: "If this Windows Web App is Always On enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},

				"api_management_api_id": {
					Description:  "The API Management API ID this Windows Web App Slot is associated with.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.AsGeneratedID(api.ParseApiIDInsensitively),
				},

				"api_definition_url": {
					Description:  "The URL to the API Definition for this Windows Web App.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.IsURLWithHTTPorHTTPS,
				},

				"application_stack": helpers.WindowsApplicationStackSchema(),

				"app_command_line": {
					Description: "The App command line to launch.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"auto_heal_setting": helpers.AutoHealSettingSchemaWindows(),

				"container_registry_use_managed_identity": {
					Description: "Whether connections for Azure Container Registry should use Managed Identity.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"container_registry_managed_identity_client_id": {
					Description:  "The Client ID of the Managed Service Identity to use for connections to the Azure Container Registry.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.IsUUID,
				},

				"default_documents": {
					Description: "A list of Default Documents for the Windows Web App.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"http2_enabled": {
					Description: "Whether the HTTP2 should be enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"ip_restriction": helpers.IpRestrictionSchema(),

				"ip_restriction_default_action": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      webapps.DefaultActionAllow,
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForDefaultAction(), false),
				},

				"scm_use_main_ip_restriction": {
					Description: "Whether the Windows Web App `ip_restriction` configuration should be used for the SCM also.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"scm_ip_restriction": helpers.IpRestrictionSchema(),

				"scm_ip_restriction_default_action": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      webapps.DefaultActionAllow,
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForDefaultAction(), false),
				},

				"local_mysql_enabled": {
					Description: "Use Local MySQL.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"load_balancing_mode": {
					Description:  "The Site load balancing.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.SiteLoadBalancingLeastRequests),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForSiteLoadBalancing(), false),
				},

				"managed_pipeline_mode": {
					Description:  "Managed pipeline mode.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.ManagedPipelineModeIntegrated),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForManagedPipelineMode(), false),
				},

				"remote_debugging_enabled": {
					Description: "Whether Remote Debugging should be enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"remote_debugging_version": {
					Description: "The Remote Debugging Version.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.StringInSlice([]string{
						"VS2022",
					}, false),
				},

				"scm_type": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"use_32_bit_worker": {
					Description: "Whether the Windows Web App should use a 32-bit worker.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true, // Variable default value depending on several factors, such as plan type?
				},

				"websockets_enabled": {
					Description: "Whether Web Sockets should be enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"ftps_state": {
					Description:  "The State of FTP / FTPS service.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.FtpsStateDisabled),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForFtpsState(), false),
				},

				"health_check_path": {
					Description:  "The path to the Health Check.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					RequiredWith: []string{"site_config.0.health_check_eviction_time_in_min"},
				},

				"health_check_eviction_time_in_min": {
					Description:  "The amount of time in minutes that a node can be unhealthy before being removed from the load balancer.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(2, 10),
					RequiredWith: []string{"site_config.0.health_check_path"},
				},

				"worker_count": {
					Description:  "The number of Workers for this Windows App Service.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.IntBetween(1, 100),
				},

				"minimum_tls_version": {
					Description:  "The configures the minimum version of TLS required for SSL requests.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.SupportedTlsVersionsOnePointTwo),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForSupportedTlsVersions(), false),
				},

				"scm_minimum_tls_version": {
					Description:  "The configures the minimum version of TLS required for SSL requests to the SCM site.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.SupportedTlsVersionsOnePointTwo),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForSupportedTlsVersions(), false),
				},

				"minimum_tls_cipher_suite": {
					Description:  "The configures the minimum cipher suite of TLS required for SSL requests.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForTlsCipherSuites(), false),
				},

				"cors": helpers.CorsSettingsSchema(),

				"handler_mapping": helpers.HandlerMappingSchema(),

				"virtual_application": helpers.VirtualApplicationsSchema(),

				"detailed_error_logging_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"linux_fx_version": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"windows_fx_version": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},
			},
		},
	}

	if !features.SixPointOh() {
		s.Elem.(*pluginsdk.Resource).Schema["vnet_route_all_enabled"] = &pluginsdk.Schema{
			Type:     pluginsdk.TypeBool,
			Optional: true,
			// Note: O+C because both vnet_route_all_enabled and virtual_network_application_traffic_enabled control the same application traffic routing setting.
			Computed:      true,
			ConflictsWith: []string{"virtual_network_application_traffic_enabled"},
			Deprecated:    "`site_config.vnet_route_all_enabled` has been deprecated in favour of the `virtual_network_application_traffic_enabled` property and will be removed in v6.0 of the AzureRM Provider",
		}
	}

	return s
}

func SiteConfigSchemaWindowsComputed() *pluginsdk.Schema {
	s := &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"always_on": {
					Description: "Whether this Windows Web App is always on.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"api_management_api_id": {
					Description: "The ID of the API Management setting linked to the Windows Web App.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"api_definition_url": {
					Description: "The ID of the APIM configuration for this Windows Web App.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"application_stack": helpers.WindowsApplicationStackSchemaComputed(),

				"app_command_line": {
					Description: "The command line used to launch this app.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"auto_heal_setting": helpers.AutoHealSettingSchemaWindowsComputed(),

				"container_registry_use_managed_identity": {
					Description: "Whether connections for Azure Container Registry use Managed Identity.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"container_registry_managed_identity_client_id": {
					Description: "The Client ID of the Managed Service Identity used for connections to the Azure Container Registry.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_documents": {
					Description: "The list of Default Documents for the Windows Web App.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"http2_enabled": {
					Description: "Whether HTTP2.0 is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"ip_restriction": helpers.IpRestrictionSchemaComputed(),

				"ip_restriction_default_action": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"scm_use_main_ip_restriction": {
					Description: "Whether the Windows Web App `ip_restriction` configuration is used for the SCM also.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"scm_ip_restriction": helpers.IpRestrictionSchemaComputed(),

				"scm_ip_restriction_default_action": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"local_mysql_enabled": {
					Description: "Whether the Local MySQL is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"load_balancing_mode": {
					Description: "The site Load Balancing Mode.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"managed_pipeline_mode": {
					Description: "The Managed Pipeline Mode.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"remote_debugging_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"remote_debugging_version": {
					Description: "The Remote Debugging Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"scm_type": {
					Description: "The Source Control Management Type in use.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"use_32_bit_worker": {
					Description: "Whether the Windows Web App uses a 32-bit worker.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"websockets_enabled": {
					Description: "Whether Web Sockets are enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"ftps_state": {
					Description: "The State of FTP / FTPS service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"health_check_path": {
					Description: "The path to the Health Check endpoint.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"health_check_eviction_time_in_min": {
					Description: "The amount of time in minutes that a node can be unhealthy before being removed from the load balancer.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"worker_count": {
					Description: "The number of Workers for this Windows App Service.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"minimum_tls_version": {
					Description: "The Minimum version of TLS for requests.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"scm_minimum_tls_version": {
					Description: "The Minimum version of TLS for requests to SCM.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"minimum_tls_cipher_suite": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"cors": helpers.CorsSettingsSchemaComputed(),

				"handler_mapping": helpers.HandlerMappingSchemaComputed(),

				"virtual_application": helpers.VirtualApplicationsSchemaComputed(),

				"detailed_error_logging_enabled": {
					Description: "Whether Detailed Error Logging is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"windows_fx_version": {
					Description: "The string representation of the Windows FX Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}

	if !features.SixPointOh() {
		s.Elem.(*pluginsdk.Resource).Schema["vnet_route_all_enabled"] = &pluginsdk.Schema{
			Type:       pluginsdk.TypeBool,
			Computed:   true,
			Deprecated: "`site_config.vnet_route_all_enabled` has been deprecated in favour of the `virtual_network_application_traffic_enabled` property and will be removed in v6.0 of the AzureRM Provider",
		}
	}

	return s
}

func (s *SiteConfigWindows) ExpandForCreate(appSettings map[string]string) (*webapps.SiteConfig, error) {
	expanded := &webapps.SiteConfig{}

	expanded.AlwaysOn = pointer.To(s.AlwaysOn)
	expanded.AutoHealEnabled = pointer.To(false)
	expanded.AcrUseManagedIdentityCreds = pointer.To(s.UseManagedIdentityACR)
	expanded.FtpsState = pointer.ToEnum[webapps.FtpsState](s.FtpsState)
	expanded.HTTP20Enabled = pointer.To(s.Http2Enabled)
	expanded.LoadBalancing = pointer.ToEnum[webapps.SiteLoadBalancing](s.LoadBalancing)
	expanded.LocalMySqlEnabled = pointer.To(s.LocalMysql)
	expanded.ManagedPipelineMode = pointer.ToEnum[webapps.ManagedPipelineMode](s.ManagedPipelineMode)
	expanded.MinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](s.MinTlsVersion)
	expanded.RemoteDebuggingEnabled = pointer.To(s.RemoteDebugging)
	expanded.ScmIPSecurityRestrictionsUseMain = pointer.To(s.ScmUseMainIpRestriction)
	expanded.ScmMinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](s.ScmMinTlsVersion)
	expanded.MinTlsCipherSuite = pointer.ToEnum[webapps.TlsCipherSuites](s.MinTlsCipherSuite)
	expanded.Use32BitWorkerProcess = pointer.To(s.Use32BitWorker)
	expanded.WebSocketsEnabled = pointer.To(s.WebSockets)
	expanded.HandlerMappings = helpers.ExpandHandlerMapping(s.HandlerMapping)
	expanded.VirtualApplications = helpers.ExpandVirtualApplications(s.VirtualApplications)
	expanded.IPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.IpRestrictionDefaultAction)
	expanded.ScmIPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.ScmIpRestrictionDefaultAction)

	if s.ApiManagementConfigId != "" {
		expanded.ApiManagementConfig = &webapps.ApiManagementConfig{
			Id: pointer.To(s.ApiManagementConfigId),
		}
	}

	if s.ApiDefinition != "" {
		expanded.ApiDefinition = &webapps.ApiDefinitionInfo{
			Url: pointer.To(s.ApiDefinition),
		}
	}

	if s.AppCommandLine != "" {
		expanded.AppCommandLine = pointer.To(s.AppCommandLine)
	}

	if len(s.ApplicationStack) == 1 {
		winAppStack := s.ApplicationStack[0]
		if winAppStack.NodeVersion != "" {
			if appSettings == nil {
				appSettings = make(map[string]string)
			}

			appSettings["WEBSITE_NODE_DEFAULT_VERSION"] = winAppStack.NodeVersion
		}
		if winAppStack.NetFrameworkVersion != "" {
			expanded.NetFrameworkVersion = pointer.To(winAppStack.NetFrameworkVersion)
		}
		if winAppStack.NetCoreVersion != "" {
			expanded.NetFrameworkVersion = pointer.To(winAppStack.NetCoreVersion)
		}
		if winAppStack.PhpVersion != "" {
			if winAppStack.PhpVersion != helpers.PhpVersionOff {
				expanded.PhpVersion = pointer.To(winAppStack.PhpVersion)
			} else {
				expanded.PhpVersion = pointer.To("")
			}
		}
		if winAppStack.JavaVersion != "" {
			expanded.JavaVersion = pointer.To(winAppStack.JavaVersion)
			switch {
			case winAppStack.JavaEmbeddedServer:
				expanded.JavaContainer = pointer.To(helpers.JavaContainerEmbeddedServer)
				expanded.JavaContainerVersion = pointer.To(helpers.JavaContainerEmbeddedServerVersion)
			case winAppStack.TomcatVersion != "":
				expanded.JavaContainer = pointer.To(helpers.JavaContainerTomcat)
				expanded.JavaContainerVersion = pointer.To(winAppStack.TomcatVersion)
			case winAppStack.JavaContainer != "":
				expanded.JavaContainer = pointer.To(winAppStack.JavaContainer)
				expanded.JavaContainerVersion = pointer.To(winAppStack.JavaContainerVersion)
			}
		}

		if winAppStack.DockerImageName != "" {
			if appSettings == nil {
				appSettings = make(map[string]string)
			}

			expanded.WindowsFxVersion = pointer.To(helpers.EncodeDockerFxStringWindows(winAppStack.DockerImageName, winAppStack.DockerRegistryUrl))
			appSettings["DOCKER_REGISTRY_SERVER_URL"] = winAppStack.DockerRegistryUrl
			appSettings["DOCKER_REGISTRY_SERVER_USERNAME"] = winAppStack.DockerRegistryUsername
			appSettings["DOCKER_REGISTRY_SERVER_PASSWORD"] = winAppStack.DockerRegistryPassword
		}
	} else {
		expanded.WindowsFxVersion = pointer.To("")
	}

	expanded.AppSettings = helpers.ExpandAppSettingsForCreate(appSettings)

	if s.ContainerRegistryUserMSI != "" {
		expanded.AcrUserManagedIdentityID = pointer.To(s.ContainerRegistryUserMSI)
	}

	if len(s.DefaultDocuments) != 0 {
		expanded.DefaultDocuments = pointer.To(s.DefaultDocuments)
	}

	if len(s.IpRestriction) != 0 {
		ipRestrictions, err := helpers.ExpandIpRestrictions(s.IpRestriction)
		if err != nil {
			return nil, fmt.Errorf("expanding IP Restrictions: %+v", err)
		}
		expanded.IPSecurityRestrictions = ipRestrictions
	}

	if len(s.ScmIpRestriction) != 0 {
		scmIpRestrictions, err := helpers.ExpandIpRestrictions(s.ScmIpRestriction)
		if err != nil {
			return nil, fmt.Errorf("expanding SCM IP Restrictions: %+v", err)
		}
		expanded.ScmIPSecurityRestrictions = scmIpRestrictions
	}

	if s.RemoteDebuggingVersion != "" {
		expanded.RemoteDebuggingVersion = pointer.To(s.RemoteDebuggingVersion)
	}

	if s.HealthCheckPath != "" {
		expanded.HealthCheckPath = pointer.To(s.HealthCheckPath)
	}

	if s.WorkerCount != 0 {
		expanded.NumberOfWorkers = pointer.To(s.WorkerCount)
	}

	if len(s.Cors) != 0 {
		expanded.Cors = helpers.ExpandCorsSettings(s.Cors)
	}

	if len(s.AutoHealSettings) != 0 {
		expanded.AutoHealEnabled = pointer.To(true)
		expanded.AutoHealRules = helpers.ExpandAutoHealSettingsWindows(s.AutoHealSettings)
	}

	return expanded, nil
}

func (s *SiteConfigWindows) ExpandForUpdate(metadata sdk.ResourceMetaData, existing *webapps.SiteConfig, appSettings map[string]string) (*webapps.SiteConfig, error) {
	expanded := webapps.SiteConfig{}
	if existing != nil {
		expanded = *existing
	}

	expanded.AlwaysOn = pointer.To(s.AlwaysOn)
	expanded.AcrUseManagedIdentityCreds = pointer.To(s.UseManagedIdentityACR)
	expanded.HTTP20Enabled = pointer.To(s.Http2Enabled)
	expanded.ScmIPSecurityRestrictionsUseMain = pointer.To(s.ScmUseMainIpRestriction)
	expanded.LocalMySqlEnabled = pointer.To(s.LocalMysql)
	expanded.RemoteDebuggingEnabled = pointer.To(s.RemoteDebugging)
	expanded.Use32BitWorkerProcess = pointer.To(s.Use32BitWorker)
	expanded.WebSocketsEnabled = pointer.To(s.WebSockets)
	expanded.IPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.IpRestrictionDefaultAction)
	expanded.ScmIPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.ScmIpRestrictionDefaultAction)

	if metadata.ResourceData.HasChange("site_config.0.api_management_api_id") {
		expanded.ApiManagementConfig = &webapps.ApiManagementConfig{
			Id: pointer.To(s.ApiManagementConfigId),
		}
	}

	if metadata.ResourceData.HasChange("site_config.0.api_definition_url") {
		expanded.ApiDefinition = &webapps.ApiDefinitionInfo{
			Url: pointer.To(s.ApiDefinition),
		}
	}

	if metadata.ResourceData.HasChange("site_config.0.app_command_line") {
		expanded.AppCommandLine = pointer.To(s.AppCommandLine)
	}

	if len(s.ApplicationStack) == 1 {
		winAppStack := s.ApplicationStack[0]

		if metadata.ResourceData.HasChange("site_config.0.application_stack.0.node_version") || winAppStack.NodeVersion != "" {
			if appSettings == nil {
				appSettings = make(map[string]string)
			}
			appSettings["WEBSITE_NODE_DEFAULT_VERSION"] = winAppStack.NodeVersion
		}

		if metadata.ResourceData.HasChanges("site_config.0.application_stack.0.dotnet_version", "site_config.0.application_stack.0.dotnet_core_version") {
			switch {
			case winAppStack.NetFrameworkVersion != "":
				expanded.NetFrameworkVersion = pointer.To(winAppStack.NetFrameworkVersion)
			case winAppStack.NetCoreVersion != "":
				expanded.NetFrameworkVersion = pointer.To(winAppStack.NetCoreVersion)
			default:
				expanded.NetFrameworkVersion = nil
			}
		}
		if metadata.ResourceData.HasChange("site_config.0.application_stack.0.php_version") {
			if winAppStack.PhpVersion != "" {
				if winAppStack.PhpVersion != helpers.PhpVersionOff {
					expanded.PhpVersion = pointer.To(winAppStack.PhpVersion)
				} else {
					expanded.PhpVersion = pointer.To("")
				}
			}
		}
		if metadata.ResourceData.HasChanges("site_config.0.application_stack.0.java_version", "site_config.0.application_stack.0.tomcat_version") {
			if winAppStack.JavaVersion != "" {
				expanded.JavaVersion = pointer.To(winAppStack.JavaVersion)
				switch {
				case winAppStack.JavaEmbeddedServer:
					expanded.JavaContainer = pointer.To(helpers.JavaContainerEmbeddedServer)
					expanded.JavaContainerVersion = pointer.To(helpers.JavaContainerEmbeddedServerVersion)
				case winAppStack.TomcatVersion != "":
					expanded.JavaContainer = pointer.To(helpers.JavaContainerTomcat)
					expanded.JavaContainerVersion = pointer.To(winAppStack.TomcatVersion)
				case winAppStack.JavaContainer != "":
					expanded.JavaContainer = pointer.To(winAppStack.JavaContainer)
					expanded.JavaContainerVersion = pointer.To(winAppStack.JavaContainerVersion)
				}
			} else {
				expanded.JavaVersion = nil
				expanded.JavaContainer = nil
				expanded.JavaContainerVersion = nil
			}
		}

		if winAppStack.DockerImageName != "" {
			expanded.WindowsFxVersion = pointer.To(helpers.EncodeDockerFxStringWindows(winAppStack.DockerImageName, winAppStack.DockerRegistryUrl))
			appSettings["DOCKER_REGISTRY_SERVER_URL"] = winAppStack.DockerRegistryUrl
			appSettings["DOCKER_REGISTRY_SERVER_USERNAME"] = winAppStack.DockerRegistryUsername
			appSettings["DOCKER_REGISTRY_SERVER_PASSWORD"] = winAppStack.DockerRegistryPassword
		}
	} else {
		expanded.WindowsFxVersion = pointer.To("")
	}

	expanded.AppSettings = helpers.ExpandAppSettingsForCreate(appSettings)

	if metadata.ResourceData.HasChange("site_config.0.handler_mapping") {
		expanded.HandlerMappings = helpers.ExpandHandlerMappingForUpdate(s.HandlerMapping)
	} else {
		expanded.HandlerMappings = helpers.ExpandHandlerMapping(s.HandlerMapping)
	}

	if metadata.ResourceData.HasChange("site_config.0.virtual_application") {
		expanded.VirtualApplications = helpers.ExpandVirtualApplicationsForUpdate(s.VirtualApplications)
	} else {
		expanded.VirtualApplications = helpers.ExpandVirtualApplications(s.VirtualApplications)
	}

	if metadata.ResourceData.HasChange("site_config.0.container_registry_managed_identity_client_id") {
		expanded.AcrUserManagedIdentityID = pointer.To(s.ContainerRegistryUserMSI)
	}

	if metadata.ResourceData.HasChange("site_config.0.default_documents") {
		expanded.DefaultDocuments = pointer.To(s.DefaultDocuments)
	}

	if metadata.ResourceData.HasChange("site_config.0.ip_restriction") {
		ipRestrictions, err := helpers.ExpandIpRestrictions(s.IpRestriction)
		if err != nil {
			return nil, err
		}

		expanded.IPSecurityRestrictions = ipRestrictions
	}

	if metadata.ResourceData.HasChange("site_config.0.ip_restriction_default_action") {
		expanded.IPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.IpRestrictionDefaultAction)
	}

	if metadata.ResourceData.HasChange("site_config.0.scm_ip_restriction") {
		scmIpRestrictions, err := helpers.ExpandIpRestrictions(s.ScmIpRestriction)
		if err != nil {
			return nil, err
		}
		expanded.ScmIPSecurityRestrictions = scmIpRestrictions
	}

	if metadata.ResourceData.HasChange("site_config.0.scm_ip_restriction_default_action") {
		expanded.ScmIPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](s.ScmIpRestrictionDefaultAction)
	}

	if metadata.ResourceData.HasChange("site_config.0.load_balancing_mode") {
		expanded.LoadBalancing = pointer.ToEnum[webapps.SiteLoadBalancing](s.LoadBalancing)
	}

	if metadata.ResourceData.HasChange("site_config.0.managed_pipeline_mode") {
		expanded.ManagedPipelineMode = pointer.ToEnum[webapps.ManagedPipelineMode](s.ManagedPipelineMode)
	}

	if metadata.ResourceData.HasChange("site_config.0.remote_debugging_version") {
		expanded.RemoteDebuggingVersion = pointer.To(s.RemoteDebuggingVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.ftps_state") {
		expanded.FtpsState = pointer.ToEnum[webapps.FtpsState](s.FtpsState)
	}

	if metadata.ResourceData.HasChange("site_config.0.health_check_path") {
		expanded.HealthCheckPath = pointer.To(s.HealthCheckPath)
	}

	if metadata.ResourceData.HasChange("site_config.0.worker_count") {
		expanded.NumberOfWorkers = pointer.To(s.WorkerCount)
	}

	if metadata.ResourceData.HasChange("site_config.0.minimum_tls_version") {
		expanded.MinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](s.MinTlsVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.scm_minimum_tls_version") {
		expanded.ScmMinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](s.ScmMinTlsVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.minimum_tls_cipher_suite") {
		expanded.MinTlsCipherSuite = pointer.ToEnum[webapps.TlsCipherSuites](s.MinTlsCipherSuite)
	}

	if metadata.ResourceData.HasChange("site_config.0.cors") {
		cors := helpers.ExpandCorsSettings(s.Cors)
		if cors == nil {
			cors = &webapps.CorsSettings{
				AllowedOrigins: &[]string{},
			}
		}
		expanded.Cors = cors
	}

	if metadata.ResourceData.HasChange("site_config.0.auto_heal_setting") {
		expanded.AutoHealEnabled = pointer.To(false)
		if len(s.AutoHealSettings) != 0 {
			expanded.AutoHealEnabled = pointer.To(true)
		}
		expanded.AutoHealRules = helpers.ExpandAutoHealSettingsWindows(s.AutoHealSettings)
	}

	return &expanded, nil
}

func (s *SiteConfigWindows) Flatten(appSiteConfig *webapps.SiteConfig, currentStack string) error {
	if appSiteConfig != nil {
		s.AlwaysOn = pointer.From(appSiteConfig.AlwaysOn)
		s.AppCommandLine = pointer.From(appSiteConfig.AppCommandLine)
		s.AutoHealSettings = helpers.FlattenAutoHealSettingsWindows(appSiteConfig.AutoHealRules)
		s.ContainerRegistryUserMSI = pointer.From(appSiteConfig.AcrUserManagedIdentityID)
		s.Cors = helpers.FlattenCorsSettings(appSiteConfig.Cors)
		s.DetailedErrorLogging = pointer.From(appSiteConfig.DetailedErrorLoggingEnabled)
		s.FtpsState = pointer.FromEnum(appSiteConfig.FtpsState)
		s.HealthCheckPath = pointer.From(appSiteConfig.HealthCheckPath)
		s.Http2Enabled = pointer.From(appSiteConfig.HTTP20Enabled)
		s.IpRestriction = helpers.FlattenIpRestrictions(appSiteConfig.IPSecurityRestrictions)
		s.LoadBalancing = pointer.FromEnum(appSiteConfig.LoadBalancing)
		s.LocalMysql = pointer.From(appSiteConfig.LocalMySqlEnabled)
		s.ManagedPipelineMode = pointer.FromEnum(appSiteConfig.ManagedPipelineMode)
		s.MinTlsVersion = pointer.FromEnum(appSiteConfig.MinTlsVersion)
		s.WorkerCount = pointer.From(appSiteConfig.NumberOfWorkers)
		s.RemoteDebugging = pointer.From(appSiteConfig.RemoteDebuggingEnabled)
		s.RemoteDebuggingVersion = strings.ToUpper(pointer.From(appSiteConfig.RemoteDebuggingVersion))
		s.ScmIpRestriction = helpers.FlattenIpRestrictions(appSiteConfig.ScmIPSecurityRestrictions)
		s.MinTlsCipherSuite = pointer.FromEnum(appSiteConfig.MinTlsCipherSuite)
		s.ScmMinTlsVersion = pointer.FromEnum(appSiteConfig.ScmMinTlsVersion)
		s.ScmType = pointer.FromEnum(appSiteConfig.ScmType)
		s.ScmUseMainIpRestriction = pointer.From(appSiteConfig.ScmIPSecurityRestrictionsUseMain)
		s.Use32BitWorker = pointer.From(appSiteConfig.Use32BitWorkerProcess)
		s.UseManagedIdentityACR = pointer.From(appSiteConfig.AcrUseManagedIdentityCreds)
		s.HandlerMapping = helpers.FlattenHandlerMapping(appSiteConfig.HandlerMappings)
		s.VirtualApplications = helpers.FlattenVirtualApplications(appSiteConfig.VirtualApplications, s.AlwaysOn)
		s.WebSockets = pointer.From(appSiteConfig.WebSocketsEnabled)
		s.IpRestrictionDefaultAction = pointer.FromEnum(appSiteConfig.IPSecurityRestrictionsDefaultAction)
		s.ScmIpRestrictionDefaultAction = pointer.FromEnum(appSiteConfig.ScmIPSecurityRestrictionsDefaultAction)

		if !features.SixPointOh() {
			s.VnetRouteAllEnabled = pointer.From(appSiteConfig.VnetRouteAllEnabled)
		}
	}

	if appSiteConfig.ApiManagementConfig != nil && appSiteConfig.ApiManagementConfig.Id != nil {
		apiId, err := api.ParseApiIDInsensitively(pointer.From(appSiteConfig.ApiManagementConfig.Id))
		if err != nil {
			return err
		}
		s.ApiManagementConfigId = apiId.ID()
	}

	if appSiteConfig.ApiDefinition != nil && appSiteConfig.ApiDefinition.Url != nil {
		s.ApiDefinition = *appSiteConfig.ApiDefinition.Url
	}

	if appSiteConfig.DefaultDocuments != nil {
		s.DefaultDocuments = *appSiteConfig.DefaultDocuments
	}

	if appSiteConfig.NumberOfWorkers != nil {
		s.WorkerCount = *appSiteConfig.NumberOfWorkers
	}

	var winAppStack helpers.ApplicationStackWindows
	if currentStack == helpers.CurrentStackDotNetCore {
		winAppStack.NetCoreVersion = pointer.From(appSiteConfig.NetFrameworkVersion)
	} else {
		winAppStack.NetFrameworkVersion = pointer.From(appSiteConfig.NetFrameworkVersion)
	}

	winAppStack.PhpVersion = pointer.From(appSiteConfig.PhpVersion)
	if winAppStack.PhpVersion == "" {
		winAppStack.PhpVersion = helpers.PhpVersionOff
	}
	winAppStack.Python = currentStack == helpers.CurrentStackPython

	// we should only set JavaVersion when  currentStack is java since the API will return the value of JavaVersion that was once set
	if currentStack == "java" {
		winAppStack.JavaVersion = pointer.From(appSiteConfig.JavaVersion)
	}
	switch pointer.From(appSiteConfig.JavaContainer) {
	case helpers.JavaContainerTomcat:
		winAppStack.TomcatVersion = pointer.From(appSiteConfig.JavaContainerVersion)
		winAppStack.JavaVersion = pointer.From(appSiteConfig.JavaVersion)
	case helpers.JavaContainerEmbeddedServer:
		winAppStack.JavaEmbeddedServer = true
		winAppStack.JavaVersion = pointer.From(appSiteConfig.JavaVersion)
	}

	s.WindowsFxVersion = pointer.From(appSiteConfig.WindowsFxVersion)

	winAppStack.CurrentStack = currentStack

	s.ApplicationStack = []helpers.ApplicationStackWindows{winAppStack}

	return nil
}

func (s *SiteConfigWindows) SetHealthCheckEvictionTime(input map[string]string) {
	if v, ok := input["WEBSITE_HEALTHCHECK_MAXPINGFAILURES"]; ok && v != "" {
		// Discarding the error here as an invalid value should result in `0`
		evictionTime, _ := strconv.Atoi(v)
		s.HealthCheckEvictionTime = int64(evictionTime)
	}
}

func (s *SiteConfigWindows) DecodeDockerAppStack(input map[string]string) {
	applicationStack := helpers.ApplicationStackWindows{}
	if len(s.ApplicationStack) == 1 {
		applicationStack = s.ApplicationStack[0]
	}

	if v, ok := input["DOCKER_REGISTRY_SERVER_URL"]; ok {
		applicationStack.DockerRegistryUrl = v
	}

	if v, ok := input["DOCKER_REGISTRY_SERVER_USERNAME"]; ok {
		applicationStack.DockerRegistryUsername = v
	}

	if v, ok := input["DOCKER_REGISTRY_SERVER_PASSWORD"]; ok {
		applicationStack.DockerRegistryPassword = v
	}

	registryHost := helpers.TrimURLScheme(applicationStack.DockerRegistryUrl)
	dockerString := strings.TrimPrefix(s.WindowsFxVersion, "DOCKER|")
	applicationStack.DockerImageName = strings.TrimPrefix(dockerString, registryHost+"/")

	s.ApplicationStack = []helpers.ApplicationStackWindows{applicationStack}
}

func (s *SiteConfigWindows) ParseNodeVersion(input map[string]string) map[string]string {
	if nodeVer, ok := input["WEBSITE_NODE_DEFAULT_VERSION"]; ok {
		if s.ApplicationStack == nil {
			s.ApplicationStack = make([]helpers.ApplicationStackWindows, 0)
			s.ApplicationStack[0] = helpers.ApplicationStackWindows{}
		}
		s.ApplicationStack[0].NodeVersion = nodeVer
		delete(input, "WEBSITE_NODE_DEFAULT_VERSION")
	}

	return input
}
