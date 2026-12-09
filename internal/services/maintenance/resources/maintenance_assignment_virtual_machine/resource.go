// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_virtual_machine

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "scope:virtual_machine_id" -compare-values "name:maintenance_configuration_id" -test-expect-non-empty -has-id-casing-bug

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/resources/maintenance_assignment_virtual_machine/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const azureMaintenanceAssignmentVirtualMachine = "azurerm_maintenance_assignment_virtual_machine"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a maintenance assignment to Virtual Machine.",
		Create:      resourceArmMaintenanceAssignmentVirtualMachineCreate,
		Read:        resourceArmMaintenanceAssignmentVirtualMachineRead,
		Delete:      resourceArmMaintenanceAssignmentVirtualMachineDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingIdentityThen(&configurationassignments.ScopedConfigurationAssignmentId{}, func(ctx context.Context, d *pluginsdk.ResourceData, m any) ([]*pluginsdk.ResourceData, error) {
			id, err := configurationassignments.ParseScopedConfigurationAssignmentID(d.Id())
			if err != nil {
				return nil, err
			}
			if _, err := virtualmachines.ParseVirtualMachineID(id.Scope); err != nil {
				return nil, err
			}
			return []*pluginsdk.ResourceData{d}, nil
		}),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&configurationassignments.ScopedConfigurationAssignmentId{}),
		},

		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.AssignmentVirtualMachineV0ToV1{},
		}),
		SchemaVersion: 1,

		Schema: maintenanceAssignmentVirtualMachineSchema(),
	}
}
