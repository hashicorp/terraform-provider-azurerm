// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package container_app_environment_maintenance_configuration

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2025-07-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate   = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

func (r Resource) ResourceType() string {
	return "azurerm_container_app_environment_maintenance_configuration"
}

func (r Resource) Description() string {
	return "Manages a Container App Environment Maintenance Configuration."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return maintenanceconfigurations.ValidateMaintenanceConfigurationID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &maintenanceconfigurations.MaintenanceConfigurationId{}
}
