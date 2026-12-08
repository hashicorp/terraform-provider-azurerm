// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_app

import (
	"math"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/appplatform/2023-05-01-preview/appplatform"
)

func springCloudAppSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Spring Cloud Application.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SpringCloudAppName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"service_name": {
			Description:  "The name of the Spring Cloud Service resource.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SpringCloudServiceName,
		},

		"addon_json": {
			Description:      "A JSON object that contains the addon configurations of the Spring Cloud Service.",
			Type:             pluginsdk.TypeString,
			Optional:         true,
			Computed:         true, // azignore:AZS007 - pre-existing violation
			ValidateFunc:     validation.StringIsJSON,
			DiffSuppressFunc: pluginsdk.SuppressJsonDiff,
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"custom_persistent_disk": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"storage_name": {
						Description:  "The name of the Spring Cloud Storage.",
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"mount_path": {
						Description:  "The mount path of the persistent disk.",
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"share_name": {
						Description:  "The share name of the Azure File share.",
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"mount_options": {
						Description: "These are the mount options for a persistent disk.",
						Type:        schema.TypeSet,
						Optional:    true,
						Elem: &schema.Schema{
							Type:         schema.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"read_only_enabled": {
						Description: "Whether the persistent disk is a readOnly one.",
						Type:        schema.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"is_public": {
			Description: "Whether the Spring Cloud Application should have a public endpoint.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"https_only": {
			Description: "Whether only HTTPS is allowed.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"ingress_settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"backend_protocol": {
						Description:  "How ingress should communicate with this app backend service.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(appplatform.BackendProtocolDefault),
						ValidateFunc: validation.StringInEnumSlice(appplatform.PossibleBackendProtocolValues(), false),
					},

					"read_timeout_in_seconds": {
						Description:  "The ingress read time out in seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      300,
						ValidateFunc: validation.IntBetween(0, math.MaxInt32),
					},

					"send_timeout_in_seconds": {
						Description:  "The ingress send time out in seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      60,
						ValidateFunc: validation.IntBetween(0, math.MaxInt32),
					},

					"session_affinity": {
						Description:  "The type of the affinity, set this to `Cookie` to enable session affinity.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(appplatform.SessionAffinityNone),
						ValidateFunc: validation.StringInEnumSlice(appplatform.PossibleSessionAffinityValues(), false),
					},

					"session_cookie_max_age": {
						Description:  "The time in seconds until the cookie expires.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(0, math.MaxInt32),
					},
				},
			},
		},

		"persistent_disk": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"size_in_gb": {
						Description:  "The size of the persistent disk in GB.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, 50),
					},

					"mount_path": {
						Description:  "The mount path of the persistent disk.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "/persistent",
						ValidateFunc: validate.MountPath,
					},
				},
			},
		},

		"public_endpoint_enabled": {
			Description: "Whether the app in a Virtual Network injected instance exposes an endpoint that is accessible from the internet.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"tls_enabled": {
			Description: "Whether End to End TLS is Enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"fqdn": {
			Description: "The Fully Qualified DNS Name of the Spring Application in the service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"url": {
			Description: "The public endpoint of the Spring Cloud Application.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
