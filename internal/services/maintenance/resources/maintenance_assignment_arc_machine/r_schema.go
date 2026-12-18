// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_arc_machine

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/hybridcompute/2024-07-10/machines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"arc_machine_id": {
			Description:  "The ID of the Arc Machine to which the Maintenance Configuration will be assigned.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: machines.ValidateMachineID,
			// The service is returning `arc_machine_id` in lower case, tracked by https://github.com/Azure/azure-rest-api-specs/issues/34824
			DiffSuppressFunc: suppress.CaseDifference,
		},

		"maintenance_configuration_id": {
			Description:  "The ID of the Maintenance Configuration.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: maintenanceconfigurations.ValidateMaintenanceConfigurationID,
			// The service is returning `maintenance_configuration_id` in lower case, tracked by https://github.com/Azure/azure-rest-api-specs/issues/34824
			DiffSuppressFunc: suppress.CaseDifference,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
