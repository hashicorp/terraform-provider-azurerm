// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_active_deployment

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/appplatform/2024-01-01-preview/appplatform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func springCloudActiveDeploymentSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"spring_cloud_app_id": {
			Description:  "The ID of the Spring Cloud Application.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(appplatform.ParseAppIDInsensitively),
		},

		"deployment_name": {
			Description:  "The name of Spring Cloud Deployment which is going to be active.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.SpringCloudDeploymentName,
		},
	}
}
