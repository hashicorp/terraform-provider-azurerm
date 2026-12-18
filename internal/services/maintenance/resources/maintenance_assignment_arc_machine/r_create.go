// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_arc_machine

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/hybridcompute/2024-07-10/machines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	hybridcomputeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/hybridcompute/client"
	maintenanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,

		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := maintenanceclient.From(metadata.Client).ConfigurationAssignmentsClient
			machineClient := hybridcomputeclient.From(metadata.Client).HybridComputeClient_v2024_07_10.Machines

			var model MaintenanceAssignmentArcMachineModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			maintenanceConfigurationId, err := maintenanceconfigurations.ParseMaintenanceConfigurationID(model.MaintenanceConfigurationId)
			if err != nil {
				return err
			}

			arcMachineId, err := machines.ParseMachineID(model.ArcMachineId)
			if err != nil {
				return err
			}

			id := configurationassignments.NewScopedConfigurationAssignmentID(arcMachineId.ID(), maintenanceConfigurationId.MaintenanceConfigurationName)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			// The assignment location is required by the API and must match the Arc Machine.
			machine, err := machineClient.Get(ctx, *arcMachineId, machines.DefaultGetOperationOptions())
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", arcMachineId, err)
			}
			if machine.Model == nil {
				return fmt.Errorf("retrieving %s: model was nil", arcMachineId)
			}

			configurationAssignment := configurationassignments.ConfigurationAssignment{
				Name:     pointer.To(maintenanceConfigurationId.MaintenanceConfigurationName),
				Location: pointer.To(location.Normalize(machine.Model.Location)),
				Properties: &configurationassignments.ConfigurationAssignmentProperties{
					MaintenanceConfigurationId: pointer.To(maintenanceConfigurationId.ID()),
					ResourceId:                 pointer.To(arcMachineId.ID()),
				},
			}

			if _, err := client.CreateOrUpdate(ctx, id, configurationAssignment); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
