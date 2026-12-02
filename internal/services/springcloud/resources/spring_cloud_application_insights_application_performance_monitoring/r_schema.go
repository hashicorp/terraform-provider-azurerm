// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_application_insights_application_performance_monitoring

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (s Resource) Arguments() map[string]*schema.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Spring Cloud Application Performance Monitoring resource for Application Insights.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"spring_cloud_service_id": {
			Description:  "The ID of the Spring Cloud Service.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(commonids.ParseSpringCloudServiceIDInsensitively),
		},

		"globally_enabled": {
			Description: "Whether the Spring Cloud Application Performance Monitoring resource for Application Insights is enabled globally.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"connection_string": {
			Description: "The instrumentation key used to push data to Application Insights.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"role_name": {
			Description: "The cloud role name used to label the component on the application map.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"role_instance": {
			Description: "The cloud role instance.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"sampling_requests_per_second": {
			Description:  "The number of requests per second for the rate-limited sampling.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},

		"sampling_percentage": {
			Description:  "The percentage for fixed-percentage sampling.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(0, 100),
		},
	}
}

func (s Resource) Attributes() map[string]*schema.Schema {
	return map[string]*pluginsdk.Schema{}
}
