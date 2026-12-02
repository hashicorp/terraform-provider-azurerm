// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account_queue_properties

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (s Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_account_id": {
			Description:  "The ID of the Storage Account to set Queue Properties on.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},

		"cors_rule": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MaxItems:     5,
			AtLeastOneOf: []string{"minute_metrics", "hour_metrics", "logging", "cors_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"allowed_origins": {
						Description: "A list of origin domains that will be allowed by CORS.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						MaxItems:    64,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},
					"exposed_headers": {
						Description: "A list of response headers that are exposed to CORS clients.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						MinItems:    1,
						MaxItems:    64,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"allowed_headers": {
						Description: "A list of headers that are allowed to be a part of the cross-origin request.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						MinItems:    1,
						MaxItems:    64,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"allowed_methods": {
						Description: "A list of HTTP methods that are allowed to be executed by the origin.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						MaxItems:    64,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice([]string{
								"DELETE",
								"GET",
								"HEAD",
								"MERGE",
								"POST",
								"OPTIONS",
								"PUT",
							}, false),
						},
					},
					"max_age_in_seconds": {
						Description:  "The number of seconds the client should cache a preflight response.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, 2000000000),
					},
				},
			},
		},

		"hour_metrics": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			MaxItems:     1,
			AtLeastOneOf: []string{"minute_metrics", "hour_metrics", "logging", "cors_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"version": {
						Description:  "The version of storage analytics to configure.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"include_apis": {
						Description: "Whether metrics should generate summary statistics for called API operations.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
					"retention_policy_days": {
						Description:  "The number of days that logs will be retained.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(1, 365),
					},
				},
			},
		},
		"logging": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			MaxItems:     1,
			AtLeastOneOf: []string{"minute_metrics", "hour_metrics", "logging", "cors_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"version": {
						Description:  "The version of storage analytics to configure.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"delete": {
						Description: "Whether all delete requests should be logged.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"read": {
						Description: "Whether all read requests should be logged.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"write": {
						Description: "Whether all write requests should be logged.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"retention_policy_days": {
						Description:  "The number of days that logs will be retained.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(1, 365),
					},
				},
			},
		},
		"minute_metrics": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			MaxItems:     1,
			AtLeastOneOf: []string{"minute_metrics", "hour_metrics", "logging", "cors_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"version": {
						Description:  "The version of storage analytics to configure.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"include_apis": {
						Description: "Whether metrics should generate summary statistics for called API operations.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
					"retention_policy_days": {
						Description:  "The number of days that logs will be retained.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(1, 365),
					},
				},
			},
		},
	}
}

func (s Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
