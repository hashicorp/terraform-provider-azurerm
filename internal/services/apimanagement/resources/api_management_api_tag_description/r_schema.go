// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_api_tag_description

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/apitag"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func apiManagementApiTagDescriptionSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"api_tag_id": {
			Description:  "The ID of the API Management API Tag.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: apitag.ValidateApiTagID,
		},

		"description": {
			Description: "The description of the Tag.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"external_documentation_url": {
			Description:  "The URL of external documentation resources describing the tag.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsURLWithHTTPorHTTPS,
		},

		"external_documentation_description": {
			Description: "The description of the external documentation resources describing the tag.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},
	}
}
