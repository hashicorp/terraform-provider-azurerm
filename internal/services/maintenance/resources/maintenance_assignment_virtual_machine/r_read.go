// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_virtual_machine

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/maintenanceconfigurations"
	maintenanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceArmMaintenanceAssignmentVirtualMachineRead(d *pluginsdk.ResourceData, meta any) error {
	client := maintenanceclient.From(meta).ConfigurationAssignmentsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := configurationassignments.ParseScopedConfigurationAssignmentID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf("checking for presence of existing %s: %+v", *id, err)
	}

	return resourceArmMaintenanceAssignmentVirtualMachineFlatten(d, id, resp.Model)
}

func resourceArmMaintenanceAssignmentVirtualMachineFlatten(d *pluginsdk.ResourceData, id *configurationassignments.ScopedConfigurationAssignmentId, model *configurationassignments.ConfigurationAssignment) error {
	vmId, err := virtualmachines.ParseVirtualMachineID(id.Scope)
	if err != nil {
		return err
	}

	d.Set("virtual_machine_id", vmId.ID())

	if model != nil {
		loc := location.NormalizeNilable(model.Location)
		// location isn't returned by the API
		if loc == "" {
			if existingLoc, ok := d.GetOk("location"); ok {
				loc = existingLoc.(string)
			}
		}
		d.Set("location", loc)

		if props := model.Properties; props != nil {
			maintenanceConfigurationId := ""
			if props.MaintenanceConfigurationId != nil {
				parsedId, err := maintenanceconfigurations.ParseMaintenanceConfigurationIDInsensitively(*props.MaintenanceConfigurationId)
				if err != nil {
					return err
				}
				maintenanceConfigurationId = parsedId.ID()
			}
			d.Set("maintenance_configuration_id", maintenanceConfigurationId)
		}
	}

	return pluginsdk.SetResourceIdentityData(d, id)
}
