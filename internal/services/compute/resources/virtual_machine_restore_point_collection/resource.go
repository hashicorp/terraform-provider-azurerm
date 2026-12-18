// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_machine_restore_point_collection

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/restorepointcollections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var _ sdk.ResourceWithUpdate = Resource{}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return restorepointcollections.ValidateRestorePointCollectionID
}

func (r Resource) ResourceType() string {
	return "azurerm_virtual_machine_restore_point_collection"
}

func (r Resource) Description() string {
	return "Manages a Virtual Machine Restore Point Collection."
}
