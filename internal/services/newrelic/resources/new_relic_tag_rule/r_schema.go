// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package new_relic_tag_rule

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/newrelic/2026-06-01/newrelicmonitorresources"
	"github.com/hashicorp/go-azure-sdk/resource-manager/newrelic/2026-06-01/tagrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"monitor_id": {
			Description:  "The ID of the New Relic Monitor this Tag Rule should be created within.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: newrelicmonitorresources.ValidateMonitorID,
		},

		"azure_active_directory_log_enabled": {
			Description: "Whether Azure Active Directory logs should be sent for the Monitor resource.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"activity_log_enabled": {
			Description: "Whether activity logs from Azure resources should be sent for the Monitor resource.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"log_tag_filter": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name (also known as the key) of the tag.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"action": {
						Description:  "Valid actions for a filtering tag. Exclusion takes priority over inclusion.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(tagrules.PossibleValuesForTagAction(), false),
					},

					"value": {
						Description: "The value of the tag.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"metric_enabled": {
			Description: "Whether metrics should be sent for the Monitor resource.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"metric_tag_filter": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name (also known as the key) of the tag.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"action": {
						Description:  "Valid actions for a filtering tag. Exclusion takes priority over inclusion.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(tagrules.PossibleValuesForTagAction(), false),
					},

					"value": {
						Description: "The value of the tag.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"subscription_log_enabled": {
			Description: "Whether subscription logs should be sent for the Monitor resource.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
