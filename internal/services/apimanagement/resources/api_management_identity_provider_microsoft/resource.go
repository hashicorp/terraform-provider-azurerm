// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_identity_provider_microsoft

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/identityprovider"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an API Management Microsoft Identity Provider.",
		Create:      resourceApiManagementIdentityProviderMicrosoftCreateUpdate,
		Read:        resourceApiManagementIdentityProviderMicrosoftRead,
		Update:      resourceApiManagementIdentityProviderMicrosoftCreateUpdate,
		Delete:      resourceApiManagementIdentityProviderMicrosoftDelete,

		Importer: helpers.IdentityProviderImportFunc(identityprovider.IdentityProviderTypeMicrosoft),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(apiManagementIdentityProviderMicrosoftSchema),
	}
}
