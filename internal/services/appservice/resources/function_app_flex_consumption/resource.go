// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package function_app_flex_consumption

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate           = Resource{}
	_ sdk.ResourceWithConfigValidation = Resource{}
)

func (r Resource) ResourceType() string {
	return "azurerm_function_app_flex_consumption"
}

func (r Resource) Description() string {
	return "Manages a Function App Running on a Flex Consumption Plan."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return commonids.ValidateFunctionAppID
}
