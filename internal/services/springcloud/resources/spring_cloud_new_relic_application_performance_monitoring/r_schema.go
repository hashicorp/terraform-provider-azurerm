// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_new_relic_application_performance_monitoring

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (s Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Spring Cloud Application Performance Monitoring resource for New Relic.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"spring_cloud_service_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.SpringCloudServiceId{}, "Spring Cloud Service"),

		"app_name": {
			Description:  "The application name used to report data to New Relic.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"license_key": {
			Description:  "The license key associated with the New Relic account. This key binds your agent's data to your account in New Relic service.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"agent_enabled": {
			Description: "Whether to enable the agent.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"app_server_port": {
			Description:  "The port number to differentiate JVMs for the same app on the same machine.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(0, 65535),
		},

		"audit_mode_enabled": {
			Description: "Whether to enable plain text logging of all data sent to New Relic to the agent logfile.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"auto_app_naming_enabled": {
			Description: "Whether to enable the reporting of data separately for each Web App.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"auto_transaction_naming_enabled": {
			Description: "Whether to enable the component-based transaction naming.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"custom_tracing_enabled": {
			Description: "Whether to enable all instrumentation using an `@Trace` annotation. Disabling this causes `@Trace` annotations to be ignored.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"labels": {
			Description: "A mapping of labels to be added to the New Relic application.",
			Type:        schema.TypeMap,
			Optional:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},

		"globally_enabled": {
			Description: "Whether the Spring Cloud Application Performance Monitoring resource for Application Insights is enabled globally.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},
	}
}

func (s Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
