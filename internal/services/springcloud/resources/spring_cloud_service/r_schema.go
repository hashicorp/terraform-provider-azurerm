// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_service

import (
	"math"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func springCloudServiceSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Spring Cloud Service resource.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SpringCloudServiceName,
		},

		// Spring Cloud Service only supports following locations, we are still supporting more locations (Wednesday, November 20, 2019 4:20 PM):
		// `East US`, `Southeast Asia`, `West Europe`, `West US 2`
		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"sku_name": {
			Description: "The SKU Name for this Spring Cloud Service.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			Default:     "S0",
			ValidateFunc: validation.StringInSlice([]string{
				"B0",
				"S0",
				"E0",
			}, false),
		},

		"sku_tier": {
			Description: "The SKU Tier for this Spring Cloud Service. The attribute is automatically computed from API response except when `managed_environment_id` is defined.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"Basic",
				"Enterprise",
				"Standard",
				"StandardGen2",
			}, false),
		},

		"managed_environment_id": {
			Description:  "The resource ID of the Managed Environment that the Spring Apps instance builds on. Can only be specified when `sku_tier` is set to `StandardGen2`.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: azure.ValidateResourceID,
		},

		"build_agent_pool_size": {
			Description: "The size for this Spring Cloud Service's default build agent pool. This field is applicable only for Spring Cloud Service with enterprise tier.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"S1",
				"S2",
				"S3",
				"S4",
				"S5",
			}, false),
		},

		"container_registry": {
			Description: "This field is applicable only for Spring Cloud Service with enterprise tier.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the container registry.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"password": {
						Description:  "The password of the container registry.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"server": {
						Description:  "The login server of the container registry.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"username": {
						Description:  "The username of the container registry.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"default_build_service": {
			Description: "This field is applicable only for Spring Cloud Service with enterprise tier.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"container_registry_name": {
						Description:  "The name of the container registry used in the default build service.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"log_stream_public_endpoint_enabled": {
			Description: "Whether to allow the log stream in a Virtual Network injected instance to be accessed from the internet.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"marketplace": {
			Description: "Can only be specified when `sku` is set to `E0`.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"plan": {
						Description:  "The plan ID of the 3rd Party Artifact that is being procured.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"publisher": {
						Description:  "The publisher ID of the 3rd Party Artifact that is being procured.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"product": {
						Description:  "The 3rd Party artifact that is being procured.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"network": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"app_subnet_id": {
						Description:  "The ID of the Subnet which should host the Spring Boot Applications deployed in this Spring Cloud Service.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},

					"service_runtime_subnet_id": {
						Description:  "The ID of the Subnet where the Service Runtime components of the Spring Cloud Service will exist.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},

					"cidr_ranges": {
						Description: "A list of (at least 3) CIDR ranges (at least /16) which are used to host the Spring Cloud infrastructure, which must not overlap with any existing CIDR ranges in the Subnet.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						ForceNew:    true,
						MinItems:    3,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"app_network_resource_group": {
						Description: "The name of the Resource Group containing network resources of Azure Spring Cloud Apps.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ForceNew:    true,
					},

					"outbound_type": {
						Description: "The egress traffic type of the Spring Cloud Service.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
						Default:     "loadBalancer",
						ValidateFunc: validation.StringInSlice([]string{
							"loadBalancer",
							"userDefinedRouting",
						}, false),
					},

					"read_timeout_seconds": {
						Description:  "Ingress read time out in seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(0, math.MaxInt32),
					},

					"service_runtime_network_resource_group": {
						Description: "The name of the Resource Group containing network resources of Azure Spring Cloud Service Runtime.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ForceNew:    true,
					},
				},
			},
		},

		"config_server_git_setting": {
			Description: "This field is applicable only for Spring Cloud Service with basic and standard tier.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"uri": {
						Description:  "The URI of the default Git repository used as the Config Server back end, should be started with `http://`, `https://`, `git@`, or `ssh://`.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ConfigServerURI,
					},

					"label": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"search_paths": {
						Description: "An array of strings used to search subdirectories of the Git repository.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"http_basic_auth": SchemaConfigServerHttpBasicAuth("config_server_git_setting.0.ssh_auth"),

					"ssh_auth": SchemaConfigServerSSHAuth("config_server_git_setting.0.http_basic_auth"),

					"repository": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "A name to identify on the Git repository, required only if repos exist.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"uri": {
									Description:  "The URI of the Git repository that's used as the Config Server back end should be started with `http://`, `https://`, `git@`, or `ssh://`.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.ConfigServerURI,
								},

								"label": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},

								"pattern": {
									Description: "An array of strings used to match an application name. For each pattern, use the `{application}/{profile}` format with wildcards.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},

								"search_paths": {
									Description: "An array of strings used to search subdirectories of the Git repository.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},

								"http_basic_auth": SchemaConfigServerHttpBasicAuth(),

								"ssh_auth": SchemaConfigServerSSHAuth(),
							},
						},
					},
				},
			},
		},

		"trace": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"connection_string": {
						Description:  "The connection string used for Application Insights.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"sample_rate": {
						Description:  "The sampling rate of Application Insights Agent.",
						Type:         pluginsdk.TypeFloat,
						Optional:     true,
						Default:      10,
						ValidateFunc: validation.FloatBetween(0, 100),
					},
				},
			},
		},

		"service_registry_enabled": {
			Description: "Whether to enable the default Service Registry. This field is applicable only for Spring Cloud Service with enterprise tier.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"outbound_public_ip_addresses": {
			Description: "A list of the outbound Public IP Addresses used by this Spring Cloud Service.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"required_network_traffic_rules": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"protocol": {
						Description: "The protocol of required traffic.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"port": {
						Description: "The port of required traffic.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},

					"ip_addresses": {
						Description: "The IP list of required traffic.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"fqdns": {
						Description: "The FQDN list of required traffic.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"direction": {
						Description: "The direction of required traffic.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"zone_redundant": {
			Description: "Whether zone redundancy is enabled for this Spring Cloud Service.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"tags": commonschema.Tags(),

		"service_registry_id": {
			Description: "The ID of the Spring Cloud Service Registry.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
