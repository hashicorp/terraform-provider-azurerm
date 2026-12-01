// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_api_portal_custom_domain

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/appplatform/2024-01-01-preview/appplatform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func springCloudApiPortalCustomDomainSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Spring Cloud API Portal Domain.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"spring_cloud_api_portal_id": {
			Description:  "The ID of the Spring Cloud API Portal.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(appplatform.ParseApiPortalIDInsensitively),
		},

		"thumbprint": {
			Description: "The thumbprint of the Spring Cloud Certificate that binds to the Spring Cloud API Portal Domain.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},
	}
}
