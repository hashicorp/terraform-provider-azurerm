// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package linux_function_app_slot

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/api"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type SiteConfigLinuxFunctionAppSlot struct {
	AlwaysOn                      bool                                       `tfschema:"always_on"`
	AppCommandLine                string                                     `tfschema:"app_command_line"`
	ApiDefinition                 string                                     `tfschema:"api_definition_url"`
	ApiManagementConfigId         string                                     `tfschema:"api_management_api_id"`
	AppInsightsInstrumentationKey string                                     `tfschema:"application_insights_key"` // App Insights Instrumentation Key
	AppInsightsConnectionString   string                                     `tfschema:"application_insights_connection_string"`
	AppScaleLimit                 int64                                      `tfschema:"app_scale_limit"`
	AppServiceLogs                []helpers.FunctionAppAppServiceLogs        `tfschema:"app_service_logs"`
	AutoSwapSlotName              string                                     `tfschema:"auto_swap_slot_name"`
	UseManagedIdentityACR         bool                                       `tfschema:"container_registry_use_managed_identity"`
	ContainerRegistryMSI          string                                     `tfschema:"container_registry_managed_identity_client_id"`
	DefaultDocuments              []string                                   `tfschema:"default_documents"`
	ElasticInstanceMinimum        int64                                      `tfschema:"elastic_instance_minimum"`
	Http2Enabled                  bool                                       `tfschema:"http2_enabled"`
	IpRestriction                 []helpers.IpRestriction                    `tfschema:"ip_restriction"`
	IpRestrictionDefaultAction    string                                     `tfschema:"ip_restriction_default_action"`
	LoadBalancing                 string                                     `tfschema:"load_balancing_mode"` // TODO - Valid for FunctionApps?
	ManagedPipelineMode           string                                     `tfschema:"managed_pipeline_mode"`
	PreWarmedInstanceCount        int64                                      `tfschema:"pre_warmed_instance_count"`
	RemoteDebugging               bool                                       `tfschema:"remote_debugging_enabled"`
	RemoteDebuggingVersion        string                                     `tfschema:"remote_debugging_version"`
	RuntimeScaleMonitoring        bool                                       `tfschema:"runtime_scale_monitoring_enabled"`
	ScmIpRestriction              []helpers.IpRestriction                    `tfschema:"scm_ip_restriction"`
	ScmIpRestrictionDefaultAction string                                     `tfschema:"scm_ip_restriction_default_action"`
	ScmType                       string                                     `tfschema:"scm_type"` // Computed?
	ScmUseMainIpRestriction       bool                                       `tfschema:"scm_use_main_ip_restriction"`
	Use32BitWorker                bool                                       `tfschema:"use_32_bit_worker"`
	WebSockets                    bool                                       `tfschema:"websockets_enabled"`
	FtpsState                     string                                     `tfschema:"ftps_state"`
	HealthCheckPath               string                                     `tfschema:"health_check_path"`
	HealthCheckEvictionTime       int64                                      `tfschema:"health_check_eviction_time_in_min"`
	WorkerCount                   int64                                      `tfschema:"worker_count"`
	ApplicationStack              []helpers.ApplicationStackLinuxFunctionApp `tfschema:"application_stack"`
	MinTlsVersion                 string                                     `tfschema:"minimum_tls_version"`
	ScmMinTlsVersion              string                                     `tfschema:"scm_minimum_tls_version"`
	MinTlsCipherSuite             string                                     `tfschema:"minimum_tls_cipher_suite"`
	Cors                          []helpers.CorsSetting                      `tfschema:"cors"`
	DetailedErrorLogging          bool                                       `tfschema:"detailed_error_logging_enabled"`
	LinuxFxVersion                string                                     `tfschema:"linux_fx_version"`
	VnetRouteAllEnabled           bool                                       `tfschema:"vnet_route_all_enabled"` // Not supported in Dynamic plans
}

func SiteConfigSchemaLinuxFunctionAppSlot() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"always_on": {
					Description: "If this Linux Web App is Always On enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					// Note: O+C because several factors change the default for this, so needs to be computed.
					Computed: true,
				},

				"api_management_api_id": {
					Description:  "The ID of the API Management API for this Linux Function App.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.AsGeneratedID(api.ParseApiIDInsensitively),
				},

				"api_definition_url": {
					Description:  "The URL of the API definition that describes this Linux Function App.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.IsURLWithHTTPorHTTPS,
				},

				"app_command_line": {
					Description: "The program and any arguments used to launch this app via the command line. (Example `node myapp.js`).",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"app_scale_limit": {
					Description: "The number of workers this Function App can scale out to. Only applicable to apps on the Consumption and Premium plan.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					// TODO Validation?
				},

				"application_insights_key": {
					Description:  "The Instrumentation Key for connecting the Linux Function App to Application Insights.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"application_insights_connection_string": {
					Description:  "The Connection String for linking the Linux Function App to Application Insights.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"application_stack": helpers.LinuxFunctionAppStackSchema(),

				"app_service_logs": helpers.FunctionAppAppServiceLogsSchema(),

				"auto_swap_slot_name": {
					Description:  "The name of the slot to automatically swap with when this slot is successfully deployed.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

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
					Description: "A list of Default Documents for the Linux Web App.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"elastic_instance_minimum": {
					Description: "The number of minimum instances for this Linux Function App. Only affects apps on Elastic Premium plans.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},

				"http2_enabled": {
					Description: "Whether the HTTP2 protocol should be enabled.",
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
					Description: "Whether the Linux Function App `ip_restriction` configuration should be used for the SCM also.",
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

				"load_balancing_mode": { // Supported on Function Apps?
					Description: "The Site load balancing mode.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Default:     "LeastRequests",
					ValidateFunc: validation.StringInSlice([]string{
						"LeastRequests", // Service default
						"WeightedRoundRobin",
						"LeastResponseTime",
						"WeightedTotalTraffic",
						"RequestHash",
						"PerSiteRoundRobin",
					}, false),
				},

				"managed_pipeline_mode": {
					Description:  "The Managed Pipeline mode.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.ManagedPipelineModeIntegrated),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForManagedPipelineMode(), false),
				},

				"pre_warmed_instance_count": {
					Description: "The number of pre-warmed instances for this Function App. Only affects apps on an Elastic Premium plan.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					// Note: O+C because Variable defaults depending on plan etc
					Computed: true,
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

				"runtime_scale_monitoring_enabled": {
					Description: "Whether Functions Runtime Scale Monitoring should be enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},

				"scm_type": {
					Description: "The SCM Type in use by the Linux Function App.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"use_32_bit_worker": {
					Description: "Whether the Linux Web App should use a 32-bit worker.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"websockets_enabled": {
					Description: "Whether Web Sockets should be enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"ftps_state": {
					Description:  "State of FTP / FTPS service for this Function App.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(webapps.FtpsStateDisabled),
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForFtpsState(), false),
				},

				"health_check_path": {
					Description: "The path to be checked for this Function App health.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"health_check_eviction_time_in_min": { // NOTE: Will evict the only node in single node configurations.
					Description:  "The amount of time in minutes that a node is unhealthy before being removed from the load balancer. Only valid in conjunction with `health_check_path`.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Default:      0,
					ValidateFunc: validation.IntBetween(2, 10),
				},

				"worker_count": {
					Description:  "The number of Workers for this Linux Function App.",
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
					Description:  "Configures the minimum version of TLS required for SSL requests to the SCM site.",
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

				"vnet_route_all_enabled": {
					Description: "Whether all outbound traffic should have Virtual Network Security Groups and User Defined Routes applied.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"detailed_error_logging_enabled": {
					Description: "Whether detailed error logging is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"linux_fx_version": {
					Description: "The Linux FX Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
}

func ExpandSiteConfigLinuxFunctionAppSlot(siteConfig []SiteConfigLinuxFunctionAppSlot, existing *webapps.SiteConfig, metadata sdk.ResourceMetaData, version string, storageString string, storageUsesMSI bool) (*webapps.SiteConfig, error) {
	if len(siteConfig) == 0 {
		return nil, nil
	}

	expanded := &webapps.SiteConfig{}
	if existing != nil {
		expanded = existing
		// need to zero fxversion to re-calculate based on changes below or removing app_stack doesn't apply
		expanded.LinuxFxVersion = pointer.To("")
	}

	appSettings := make([]webapps.NameValuePair, 0)

	appSettings = append(appSettings, webapps.NameValuePair{
		Name:  pointer.To("FUNCTIONS_EXTENSION_VERSION"),
		Value: pointer.To(version),
	})

	if storageUsesMSI {
		appSettings = append(appSettings, webapps.NameValuePair{
			Name:  pointer.To("AzureWebJobsStorage__accountName"),
			Value: pointer.To(storageString),
		})
	} else {
		appSettings = append(appSettings, webapps.NameValuePair{
			Name:  pointer.To("AzureWebJobsStorage"),
			Value: pointer.To(storageString),
		})
	}

	linuxSlotSiteConfig := siteConfig[0]

	if metadata.ResourceData.HasChanges("site_config.0.health_check_path", "site_config.0.health_check_eviction_time_in_min") {
		v := strconv.FormatInt(linuxSlotSiteConfig.HealthCheckEvictionTime, 10)
		if v == "0" || linuxSlotSiteConfig.HealthCheckPath == "" {
			appSettings = helpers.UpdateOrAppendAppSettings(appSettings, "WEBSITE_HEALTHCHECK_MAXPINGFAILURES", v, true)
		} else {
			appSettings = helpers.UpdateOrAppendAppSettings(appSettings, "WEBSITE_HEALTHCHECK_MAXPINGFAILURES", v, false)
		}
	}

	expanded.AlwaysOn = pointer.To(linuxSlotSiteConfig.AlwaysOn)

	if metadata.ResourceData.HasChange("site_config.0.auto_swap_slot_name") {
		expanded.AutoSwapSlotName = pointer.To(linuxSlotSiteConfig.AutoSwapSlotName)
	}

	if metadata.ResourceData.HasChange("site_config.0.app_scale_limit") {
		expanded.FunctionAppScaleLimit = pointer.To(linuxSlotSiteConfig.AppScaleLimit)
	}

	if linuxSlotSiteConfig.AppInsightsConnectionString != "" {
		appSettings = append(appSettings, webapps.NameValuePair{
			Name:  pointer.To("APPLICATIONINSIGHTS_CONNECTION_STRING"),
			Value: pointer.To(linuxSlotSiteConfig.AppInsightsConnectionString),
		})
	}

	if linuxSlotSiteConfig.AppInsightsInstrumentationKey != "" {
		appSettings = append(appSettings, webapps.NameValuePair{
			Name:  pointer.To("APPINSIGHTS_INSTRUMENTATIONKEY"),
			Value: pointer.To(linuxSlotSiteConfig.AppInsightsInstrumentationKey),
		})
	}

	if metadata.ResourceData.HasChange("site_config.0.api_management_api_id") {
		expanded.ApiManagementConfig = &webapps.ApiManagementConfig{
			Id: pointer.To(linuxSlotSiteConfig.ApiManagementConfigId),
		}
	}

	if metadata.ResourceData.HasChange("site_config.0.api_definition_url") {
		expanded.ApiDefinition = &webapps.ApiDefinitionInfo{
			Url: pointer.To(linuxSlotSiteConfig.ApiDefinition),
		}
	}

	if metadata.ResourceData.HasChange("site_config.0.app_command_line") {
		expanded.AppCommandLine = pointer.To(linuxSlotSiteConfig.AppCommandLine)
	}

	if len(linuxSlotSiteConfig.ApplicationStack) > 0 {
		linuxAppStack := linuxSlotSiteConfig.ApplicationStack[0]
		if linuxAppStack.DotNetVersion != "" {
			if linuxAppStack.DotNetIsolated {
				appSettings = append(appSettings, webapps.NameValuePair{
					Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
					Value: pointer.To("dotnet-isolated"),
				})
				expanded.LinuxFxVersion = pointer.To("DOTNET-ISOLATED|" + linuxAppStack.DotNetVersion)
			} else {
				appSettings = append(appSettings, webapps.NameValuePair{
					Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
					Value: pointer.To("dotnet"),
				})
				expanded.LinuxFxVersion = pointer.To("DOTNET|" + linuxAppStack.DotNetVersion)
			}
		}

		if linuxAppStack.NodeVersion != "" {
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
				Value: pointer.To("node"),
			})
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("WEBSITE_NODE_DEFAULT_VERSION"),
				Value: pointer.To(linuxAppStack.NodeVersion),
			})
			expanded.LinuxFxVersion = pointer.To("NODE|" + linuxAppStack.NodeVersion)
		}

		if linuxAppStack.PythonVersion != "" {
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
				Value: pointer.To("python"),
			})
			expanded.LinuxFxVersion = pointer.To("Python|" + linuxAppStack.PythonVersion)
		}

		if linuxAppStack.JavaVersion != "" {
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
				Value: pointer.To("java"),
			})
			expanded.LinuxFxVersion = pointer.To("Java|" + linuxAppStack.JavaVersion)
		}

		if linuxAppStack.PowerShellCoreVersion != "" {
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
				Value: pointer.To("powershell"),
			})
			expanded.LinuxFxVersion = pointer.To("PowerShell|" + linuxAppStack.PowerShellCoreVersion)
		}

		if linuxAppStack.CustomHandler {
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
				Value: pointer.To("custom"),
			})
			expanded.LinuxFxVersion = pointer.To("") // Custom needs an explicit empty string here
		}

		if len(linuxAppStack.Docker) == 1 {
			dockerConfig := linuxAppStack.Docker[0]
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("DOCKER_REGISTRY_SERVER_URL"),
				Value: pointer.To(dockerConfig.RegistryURL),
			})
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("DOCKER_REGISTRY_SERVER_USERNAME"),
				Value: pointer.To(dockerConfig.RegistryUsername),
			})
			appSettings = append(appSettings, webapps.NameValuePair{
				Name:  pointer.To("DOCKER_REGISTRY_SERVER_PASSWORD"),
				Value: pointer.To(dockerConfig.RegistryPassword),
			})
			// The registry URL is documented (and stored) with its scheme, e.g. `https://myregistry.azurecr.io`,
			// but the image reference in `linuxFxVersion` must not contain it. Strip it the same way
			// `ExpandSiteConfigLinuxFunctionApp` does, otherwise an update of an unrelated attribute (e.g. `app_settings`)
			// rewrites `linuxFxVersion` as `DOCKER|https://myregistry.azurecr.io/image:tag` and the container can no longer start.
			dockerUrl := dockerConfig.RegistryURL
			for _, prefix := range helpers.UrlSchemes {
				if strings.HasPrefix(dockerConfig.RegistryURL, prefix) {
					dockerUrl = strings.TrimPrefix(dockerConfig.RegistryURL, prefix)
					continue
				}
			}
			expanded.LinuxFxVersion = pointer.To(fmt.Sprintf("DOCKER|%s/%s:%s", dockerUrl, dockerConfig.ImageName, dockerConfig.ImageTag))
		}
	} else {
		appSettings = append(appSettings, webapps.NameValuePair{
			Name:  pointer.To("FUNCTIONS_WORKER_RUNTIME"),
			Value: pointer.To(""),
		})
		expanded.LinuxFxVersion = pointer.To("")
	}

	expanded.AcrUseManagedIdentityCreds = pointer.To(linuxSlotSiteConfig.UseManagedIdentityACR)

	if metadata.ResourceData.HasChange("site_config.0.elastic_instance_minimum") {
		expanded.MinimumElasticInstanceCount = pointer.To(linuxSlotSiteConfig.ElasticInstanceMinimum)
	}

	expanded.VnetRouteAllEnabled = pointer.To(linuxSlotSiteConfig.VnetRouteAllEnabled)

	if metadata.ResourceData.HasChange("site_config.0.container_registry_managed_identity_client_id") {
		expanded.AcrUserManagedIdentityID = pointer.To(linuxSlotSiteConfig.ContainerRegistryMSI)
	}

	if metadata.ResourceData.HasChange("site_config.0.default_documents") {
		expanded.DefaultDocuments = &linuxSlotSiteConfig.DefaultDocuments
	}

	expanded.HTTP20Enabled = pointer.To(linuxSlotSiteConfig.Http2Enabled)

	if metadata.ResourceData.HasChange("site_config.0.ip_restriction") {
		ipRestrictions, err := helpers.ExpandIpRestrictions(linuxSlotSiteConfig.IpRestriction)
		if err != nil {
			return nil, err
		}
		expanded.IPSecurityRestrictions = ipRestrictions
	}

	if metadata.ResourceData.HasChange("site_config.0.ip_restriction_default_action") {
		expanded.IPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](linuxSlotSiteConfig.IpRestrictionDefaultAction)
	}

	expanded.ScmIPSecurityRestrictionsUseMain = pointer.To(linuxSlotSiteConfig.ScmUseMainIpRestriction)

	if metadata.ResourceData.HasChange("site_config.0.scm_ip_restriction") {
		scmIpRestrictions, err := helpers.ExpandIpRestrictions(linuxSlotSiteConfig.ScmIpRestriction)
		if err != nil {
			return nil, err
		}
		expanded.ScmIPSecurityRestrictions = scmIpRestrictions
	}

	if metadata.ResourceData.HasChange("site_config.0.scm_ip_restriction_default_action") {
		expanded.ScmIPSecurityRestrictionsDefaultAction = pointer.ToEnum[webapps.DefaultAction](linuxSlotSiteConfig.ScmIpRestrictionDefaultAction)
	}

	if metadata.ResourceData.HasChange("site_config.0.load_balancing_mode") {
		expanded.LoadBalancing = pointer.ToEnum[webapps.SiteLoadBalancing](linuxSlotSiteConfig.LoadBalancing)
	}

	if metadata.ResourceData.HasChange("site_config.0.managed_pipeline_mode") {
		expanded.ManagedPipelineMode = pointer.ToEnum[webapps.ManagedPipelineMode](linuxSlotSiteConfig.ManagedPipelineMode)
	}

	if metadata.ResourceData.HasChange("site_config.0.remote_debugging_enabled") {
		expanded.RemoteDebuggingEnabled = pointer.To(linuxSlotSiteConfig.RemoteDebugging)
	}

	if metadata.ResourceData.HasChange("site_config.0.remote_debugging_version") {
		expanded.RemoteDebuggingVersion = pointer.To(linuxSlotSiteConfig.RemoteDebuggingVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.runtime_scale_monitoring_enabled") {
		expanded.FunctionsRuntimeScaleMonitoringEnabled = pointer.To(linuxSlotSiteConfig.RuntimeScaleMonitoring)
	}

	expanded.Use32BitWorkerProcess = pointer.To(linuxSlotSiteConfig.Use32BitWorker)

	expanded.WebSocketsEnabled = pointer.To(linuxSlotSiteConfig.WebSockets)

	if metadata.ResourceData.HasChange("site_config.0.ftps_state") {
		expanded.FtpsState = pointer.ToEnum[webapps.FtpsState](linuxSlotSiteConfig.FtpsState)
	}

	if metadata.ResourceData.HasChange("site_config.0.health_check_path") {
		expanded.HealthCheckPath = pointer.To(linuxSlotSiteConfig.HealthCheckPath)
	}

	if metadata.ResourceData.HasChange("site_config.0.worker_count") {
		expanded.NumberOfWorkers = pointer.To(linuxSlotSiteConfig.WorkerCount)
	}

	if metadata.ResourceData.HasChange("site_config.0.minimum_tls_version") {
		expanded.MinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](linuxSlotSiteConfig.MinTlsVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.scm_minimum_tls_version") {
		expanded.ScmMinTlsVersion = pointer.ToEnum[webapps.SupportedTlsVersions](linuxSlotSiteConfig.ScmMinTlsVersion)
	}

	if metadata.ResourceData.HasChange("site_config.0.minimum_tls_cipher_suite") {
		expanded.MinTlsCipherSuite = pointer.ToEnum[webapps.TlsCipherSuites](linuxSlotSiteConfig.MinTlsCipherSuite)
	}

	if metadata.ResourceData.HasChange("site_config.0.cors") {
		expanded.Cors = helpers.ExpandCorsSettings(linuxSlotSiteConfig.Cors)
	}

	if metadata.ResourceData.HasChange("site_config.0.pre_warmed_instance_count") {
		expanded.PreWarmedInstanceCount = pointer.To(linuxSlotSiteConfig.PreWarmedInstanceCount)
	}

	expanded.AppSettings = &appSettings

	return expanded, nil
}

func FlattenSiteConfigLinuxFunctionAppSlot(functionAppSlotSiteConfig *webapps.SiteConfig) (*SiteConfigLinuxFunctionAppSlot, error) {
	if functionAppSlotSiteConfig == nil {
		return nil, errors.New("flattening site config: SiteConfig was nil")
	}

	result := &SiteConfigLinuxFunctionAppSlot{
		AlwaysOn:                      pointer.From(functionAppSlotSiteConfig.AlwaysOn),
		AppCommandLine:                pointer.From(functionAppSlotSiteConfig.AppCommandLine),
		AppScaleLimit:                 pointer.From(functionAppSlotSiteConfig.FunctionAppScaleLimit),
		AutoSwapSlotName:              pointer.From(functionAppSlotSiteConfig.AutoSwapSlotName),
		ContainerRegistryMSI:          pointer.From(functionAppSlotSiteConfig.AcrUserManagedIdentityID),
		Cors:                          helpers.FlattenCorsSettings(functionAppSlotSiteConfig.Cors),
		DetailedErrorLogging:          pointer.From(functionAppSlotSiteConfig.DetailedErrorLoggingEnabled),
		HealthCheckPath:               pointer.From(functionAppSlotSiteConfig.HealthCheckPath),
		Http2Enabled:                  pointer.From(functionAppSlotSiteConfig.HTTP20Enabled),
		LinuxFxVersion:                pointer.From(functionAppSlotSiteConfig.LinuxFxVersion),
		LoadBalancing:                 pointer.FromEnum(functionAppSlotSiteConfig.LoadBalancing),
		ManagedPipelineMode:           pointer.FromEnum(functionAppSlotSiteConfig.ManagedPipelineMode),
		WorkerCount:                   pointer.From(functionAppSlotSiteConfig.NumberOfWorkers),
		ScmType:                       pointer.FromEnum(functionAppSlotSiteConfig.ScmType),
		FtpsState:                     pointer.FromEnum(functionAppSlotSiteConfig.FtpsState),
		RuntimeScaleMonitoring:        pointer.From(functionAppSlotSiteConfig.FunctionsRuntimeScaleMonitoringEnabled),
		MinTlsVersion:                 pointer.FromEnum(functionAppSlotSiteConfig.MinTlsVersion),
		ScmMinTlsVersion:              pointer.FromEnum(functionAppSlotSiteConfig.ScmMinTlsVersion),
		MinTlsCipherSuite:             pointer.FromEnum(functionAppSlotSiteConfig.MinTlsCipherSuite),
		PreWarmedInstanceCount:        pointer.From(functionAppSlotSiteConfig.PreWarmedInstanceCount),
		ElasticInstanceMinimum:        pointer.From(functionAppSlotSiteConfig.MinimumElasticInstanceCount),
		Use32BitWorker:                pointer.From(functionAppSlotSiteConfig.Use32BitWorkerProcess),
		WebSockets:                    pointer.From(functionAppSlotSiteConfig.WebSocketsEnabled),
		ScmUseMainIpRestriction:       pointer.From(functionAppSlotSiteConfig.ScmIPSecurityRestrictionsUseMain),
		UseManagedIdentityACR:         pointer.From(functionAppSlotSiteConfig.AcrUseManagedIdentityCreds),
		RemoteDebugging:               pointer.From(functionAppSlotSiteConfig.RemoteDebuggingEnabled),
		RemoteDebuggingVersion:        strings.ToUpper(pointer.From(functionAppSlotSiteConfig.RemoteDebuggingVersion)),
		VnetRouteAllEnabled:           pointer.From(functionAppSlotSiteConfig.VnetRouteAllEnabled),
		IpRestrictionDefaultAction:    pointer.FromEnum(functionAppSlotSiteConfig.IPSecurityRestrictionsDefaultAction),
		ScmIpRestrictionDefaultAction: pointer.FromEnum(functionAppSlotSiteConfig.ScmIPSecurityRestrictionsDefaultAction),
	}

	if v := functionAppSlotSiteConfig.ApiDefinition; v != nil && v.Url != nil {
		result.ApiDefinition = *v.Url
	}

	if v := functionAppSlotSiteConfig.ApiManagementConfig; v != nil && v.Id != nil {
		result.ApiManagementConfigId = *v.Id
	}

	if functionAppSlotSiteConfig.IPSecurityRestrictions != nil {
		result.IpRestriction = helpers.FlattenIpRestrictions(functionAppSlotSiteConfig.IPSecurityRestrictions)
	}

	if functionAppSlotSiteConfig.ScmIPSecurityRestrictions != nil {
		result.ScmIpRestriction = helpers.FlattenIpRestrictions(functionAppSlotSiteConfig.ScmIPSecurityRestrictions)
	}

	if v := functionAppSlotSiteConfig.DefaultDocuments; v != nil {
		result.DefaultDocuments = *v
	}

	var appStack []helpers.ApplicationStackLinuxFunctionApp
	if functionAppSlotSiteConfig.LinuxFxVersion != nil {
		decoded, err := helpers.DecodeFunctionAppLinuxFxVersion(*functionAppSlotSiteConfig.LinuxFxVersion)
		if err != nil {
			return nil, fmt.Errorf("flattening site config: %+v", err)
		}
		appStack = decoded
	}
	result.ApplicationStack = appStack

	return result, nil
}
