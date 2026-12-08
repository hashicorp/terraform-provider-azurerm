// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elastic_cloud_serverless

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/elastic/2025-06-01/elasticmonitorresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/elastic/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Elastic Cloud Serverless project.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ElasticName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"configuration_type": {
			Description:  "The Elastic project configuration type.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(elasticmonitorresources.PossibleValuesForConfigurationType(), false),
		},

		"elastic_cloud_email_address": {
			Description:  "The email address of the Elastic Cloud user associated with the authenticated Azure principal.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsEmailAddress,
		},

		"kind": {
			Description:  "The Serverless resource kind associated with the selected Elastic project and Marketplace plan.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"offer_id": {
			Description: "The Elastic Marketplace offer ID associated with the selected SKU and project type.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(regexp.MustCompile(`^[a-z0-9_-]{1,50}$`),
				"must be between 1 and 50 characters in length and contain only lowercase letters, numbers, hyphens and underscores"),
		},

		"project_type": {
			Description: "The Elastic project type.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(elasticmonitorresources.ProjectTypeElasticsearch),
				string(elasticmonitorresources.ProjectTypeObservability),
				string(elasticmonitorresources.ProjectTypeSecurity),
			}, false),
		},

		"sku": {
			Description:  "The name of the Elastic Marketplace SKU.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"term_id": {
			Description:  "The Elastic Marketplace term ID associated with the selected SKU.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotWhiteSpace,
		},

		"generate_api_key": {
			Description: "Whether Elastic should generate an API key for the project.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"monitoring_enabled": {
			Description: "Whether monitoring is enabled for the Elastic Cloud Serverless project.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"plan_id": {
			Description: "The Elastic Marketplace plan ID.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			Default:     "ess-consumption-2024",
			ValidateFunc: validation.StringMatch(regexp.MustCompile(`^[a-z0-9_-]{1,50}$`),
				"must be between 1 and 50 characters in length and contain only lowercase letters, numbers, hyphens and underscores"),
		},

		"publisher_id": {
			Description:  "The Elastic Marketplace publisher ID.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      "elastic",
			ValidateFunc: validation.StringIsNotWhiteSpace,
		},

		"tags": commonschema.TagsForceNew(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"elastic_cloud_deployment_id": {
			Description: "The ID of the deployment within Elastic Cloud.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"elasticsearch_service_url": {
			Description: "The URL of the Elasticsearch service associated with this project.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"kibana_service_url": {
			Description: "The URL of the Kibana service associated with this project.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"kibana_sso_uri": {
			Description: "The URI used for SSO to the Kibana service associated with this project.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
