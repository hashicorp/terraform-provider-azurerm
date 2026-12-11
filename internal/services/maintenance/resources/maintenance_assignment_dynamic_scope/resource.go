// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_dynamic_scope

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/resources/maintenance_assignment_dynamic_scope/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var _ sdk.Resource = Resource{}

func (Resource) ResourceType() string {
	return "azurerm_maintenance_assignment_dynamic_scope"
}

func (Resource) Description() string {
	return "Manages a Dynamic Maintenance Assignment."
}

func (Resource) IDValidationFunc() func(any, string) ([]string, []error) {
	return configurationassignments.ValidateConfigurationAssignmentID
}

func (Resource) StateUpgraders() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: 1,
		Upgraders: map[int]pluginsdk.StateUpgrade{
			0: migration.AssignmentDynamicScopeV0ToV1{},
		},
	}
}
