// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_arc_machine

import (
	"context"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/hybridcompute/2024-07-10/machines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "scope:arc_machine_id" -compare-values "name:maintenance_configuration_id" -no-subscription-id

var (
	_ sdk.Resource                   = Resource{}
	_ sdk.ResourceWithIdentity       = Resource{}
	_ sdk.ResourceWithCustomImporter = Resource{}
)

type Resource struct{}

type MaintenanceAssignmentArcMachineModel struct {
	ArcMachineId               string `tfschema:"arc_machine_id"`
	MaintenanceConfigurationId string `tfschema:"maintenance_configuration_id"`
}

func (Resource) ModelObject() any {
	return &MaintenanceAssignmentArcMachineModel{}
}

func (Resource) ResourceType() string {
	return "azurerm_maintenance_assignment_arc_machine"
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return configurationassignments.ValidateScopedConfigurationAssignmentID
}

func (Resource) Identity() resourceids.ResourceId {
	return &configurationassignments.ScopedConfigurationAssignmentId{}
}

func (Resource) CustomImporter() sdk.ResourceRunFunc {
	return func(ctx context.Context, metadata sdk.ResourceMetaData) error {
		id, err := configurationassignments.ParseScopedConfigurationAssignmentID(metadata.ResourceData.Id())
		if err != nil {
			return err
		}

		// The generic scoped ID also accepts assignments on VMs and Dedicated Hosts.
		// Validate the parent so both ID and identity imports only accept Arc Machine assignments.
		if _, err := machines.ParseMachineID(id.Scope); err != nil {
			return err
		}

		return nil
	}
}
