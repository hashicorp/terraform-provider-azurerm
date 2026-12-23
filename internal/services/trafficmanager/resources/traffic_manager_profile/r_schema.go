// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package traffic_manager_profile

import (
	"math"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/trafficmanager/2022-04-01/profiles"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/trafficmanager/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func trafficManagerProfileSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Traffic Manager Profile.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": azure.SchemaResourceGroupNameDiffSuppress(),

		"traffic_routing_method": {
			Description:  "The algorithm used to route traffic.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(profiles.PossibleValuesForTrafficRoutingMethod(), false),
		},

		"dns_config": {
			Description: "This block specifies the DNS configuration of the Profile.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"relative_name": {
						Type:     pluginsdk.TypeString,
						Required: true,
						ForceNew: true,
					},
					"ttl": {
						Description:  "The TTL value of the Profile used by Local DNS resolvers and clients.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, math.MaxInt32),
					},
				},
			},
		},

		"monitor_config": {
			Description: "This block specifies the Endpoint monitoring configuration for the Profile.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"expected_status_code_ranges": {
						Description: "A list of status code ranges in the format of `100-101`.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validate.StatusCodeRange,
						},
					},

					"custom_header": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "The name of the custom header.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"value": {
									Description: "The value of custom header. Applicable for HTTP and HTTPS protocol.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
							},
						},
					},

					"protocol": {
						Description:  "The protocol used by the monitoring checks.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(profiles.PossibleValuesForMonitorProtocol(), false),
					},

					"port": {
						Description:  "The port number used by the monitoring checks.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 65535),
					},

					"path": {
						Description: "The path used by the monitoring checks.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"interval_in_seconds": {
						Description:  "The interval used to check the endpoint health from a Traffic Manager probing agent. You can specify two values here: `30` (normal probing) and `10` (fast probing).",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      30,
						ValidateFunc: validation.IntInSlice([]int{10, 30}),
					},

					"timeout_in_seconds": {
						Description:  "The amount of time the Traffic Manager probing agent should wait before considering that check a failure when a health check probe is sent to the endpoint. If `interval_in_seconds` is set to `30`, then `timeout_in_seconds` can be between `5` and `10`. If `interval_in_seconds` is set to `10`, then valid values are between `5` and `9` and `timeout_in_seconds` is required.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      10,
						ValidateFunc: validation.IntBetween(5, 10),
					},

					"tolerated_number_of_failures": {
						Description:  "The number of failures a Traffic Manager probing agent tolerates before marking that endpoint as unhealthy.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      3,
						ValidateFunc: validation.IntBetween(0, 9),
					},
				},
			},
		},

		"profile_status": {
			Description:  "The status of the profile.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(profiles.ProfileStatusEnabled),
			ValidateFunc: validation.StringInSlice(profiles.PossibleValuesForProfileStatus(), false),
		},

		"max_return": {
			Description: "The amount of endpoints to return for DNS queries to this Profile.",
			// azignore:AZP003 - named `maximum_return` in the data source to follow new naming conventions
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(1, 8),
		},

		"traffic_view_enabled": {
			Description: "Whether Traffic View is enabled for the Traffic Manager Profile.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"fqdn": {
			Description: "The FQDN of the created Profile.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.Tags(),
	}
}
