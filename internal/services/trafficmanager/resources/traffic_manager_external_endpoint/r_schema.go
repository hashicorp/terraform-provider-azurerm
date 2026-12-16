// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package traffic_manager_external_endpoint

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/trafficmanager/2022-04-01/profiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func trafficManagerExternalEndpointSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the External Endpoint.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"profile_id": {
			Description:  "The ID of the Traffic Manager Profile that this External Endpoint should be created within.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: profiles.ValidateTrafficManagerProfileID,
		},

		"target": {
			Description:  "The FQDN DNS name of the target.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.NoZeroValues,
		},

		"weight": {
			Description:  "How much traffic should be distributed to this endpoint, this must be specified for Profiles using the Weighted traffic routing method.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      1,
			ValidateFunc: validation.IntBetween(1, 1000),
		},

		"enabled": {
			Description: "Whether the endpoint is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"always_serve_enabled": {
			Description: "If Always Serve is enabled, probing for endpoint health will be disabled and endpoints will be included in the traffic routing method.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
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
						ValidateFunc: validation.NoZeroValues,
					},
					"value": {
						Description:  "The value of custom header. Applicable for HTTP and HTTPS protocol.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.NoZeroValues,
					},
				},
			},
		},

		"priority": {
			Description: "The priority of this Endpoint, this must be specified for Profiles using the `Priority` traffic routing method. Supports values between 1 and 1000, with no Endpoints sharing the same value. If omitted the value will be computed in order of creation.",
			Type:        pluginsdk.TypeInt,
			Optional:    true,
			// NOTE: O+C the API dynamically increments the default value for priority depending on the number of endpoints
			Computed:     true,
			ValidateFunc: validation.IntBetween(1, 1000),
		},

		"endpoint_location": {
			Description:      "The Azure location of the Endpoint, this must be specified for Profiles using the `Performance` routing method.",
			Type:             pluginsdk.TypeString,
			Optional:         true,
			Computed:         true, // azignore:AZS007 - pre-existing violation
			StateFunc:        location.StateFunc,
			DiffSuppressFunc: location.DiffSuppressFunc,
		},

		"geo_mappings": {
			Description: "A list of Geographic Regions used to distribute traffic, such as `WORLD`, `UK` or `DE`. The same location can't be specified in two endpoints. [See the Geographic Hierarchies documentation for more information](https://learn.microsoft.com/rest/api/trafficmanager/geographichierarchies/getdefault).",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
		},

		"subnet": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"first": {
						Description:  "The first IP Address in this subnet.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.IsIPv4Address,
					},
					"last": {
						Description:  "The last IP Address in this subnet.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.IsIPv4Address,
					},
					"scope": {
						Description:  "The block size (number of leading bits in the subnet mask).",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(0, 32),
					},
				},
			},
		},
	}
}
