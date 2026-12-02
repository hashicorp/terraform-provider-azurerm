// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package nginx_api_key

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2025-11-01/nginxdeploymentapikeyresponses"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var _ sdk.ResourceWithUpdate = (*Resource)(nil)

func (m Resource) ResourceType() string {
	return "azurerm_nginx_api_key"
}

func (m Resource) Description() string {
	return "Manages the Dataplane API Key for an Nginx Deployment."
}

func (m Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return nginxdeploymentapikeyresponses.ValidateApiKeyID
}
