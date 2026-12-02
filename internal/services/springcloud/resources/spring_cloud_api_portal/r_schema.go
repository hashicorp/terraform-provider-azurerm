// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_api_portal

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appplatform/2024-01-01-preview/appplatform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (s Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Spring Cloud API Portal.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"default",
			}, false),
		},

		"spring_cloud_service_id": {
			Description:  "The ID of the Spring Cloud Service.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateSpringCloudServiceID,
		},

		"api_try_out_enabled": {
			Description: "Whether the API try-out feature is enabled. When enabled, users can try out the API by sending requests and viewing responses in API portal.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"gateway_ids": {
			Description: "A list of Spring Cloud Gateway.",
			Type:        pluginsdk.TypeSet,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: appplatform.ValidateGatewayID,
			},
		},

		"https_only_enabled": {
			Description: "Whether to allow only HTTPS.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"instance_count": {
			Description:  "The required instance count of the Spring Cloud API Portal.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      1,
			ValidateFunc: validation.IntBetween(1, 500),
		},

		"public_network_access_enabled": {
			Description: "Whether the public network access is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"sso": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"client_id": {
						Description: "The public identifier for the application.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"client_secret": {
						Description: "The secret known only to the application and the authorization server.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"issuer_uri": {
						Description: "The URI of Issuer Identifier.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"scope": {
						Description: "It defines the specific actions applications can be allowed to do on a user's behalf.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},
	}
}

func (s Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"url": {
			Description: "The URL of the API portal.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
