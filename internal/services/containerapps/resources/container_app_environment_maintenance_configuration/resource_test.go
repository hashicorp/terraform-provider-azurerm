// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package container_app_environment_maintenance_configuration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2025-07-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containerappsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containerapps/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ContainerAppEnvironmentMaintenanceConfigurationResource struct{}

func TestAccContainerAppEnvironmentMaintenanceConfiguration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_app_environment_maintenance_configuration", "test")
	r := ContainerAppEnvironmentMaintenanceConfigurationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccContainerAppEnvironmentMaintenanceConfiguration_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_app_environment_maintenance_configuration", "test")
	r := ContainerAppEnvironmentMaintenanceConfigurationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccContainerAppEnvironmentMaintenanceConfiguration_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_app_environment_maintenance_configuration", "test")
	r := ContainerAppEnvironmentMaintenanceConfigurationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func (r ContainerAppEnvironmentMaintenanceConfigurationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := maintenanceconfigurations.ParseMaintenanceConfigurationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := containerappsclient.From(client).MaintenanceConfigurationsClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(true), nil
}

func (r ContainerAppEnvironmentMaintenanceConfigurationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_container_app_environment_maintenance_configuration" "test" {
  container_app_environment_id = azurerm_container_app_environment.test.id

  maintenance_window {
    day_of_week       = "Sunday"
    start_hour_in_utc = 1
    duration_in_hours = 8
  }
}
`, r.template(data))
}

func (r ContainerAppEnvironmentMaintenanceConfigurationResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_container_app_environment_maintenance_configuration" "test" {
  container_app_environment_id = azurerm_container_app_environment.test.id

  maintenance_window {
    day_of_week       = "Saturday"
    start_hour_in_utc = 2
    duration_in_hours = 10
  }
}
`, r.template(data))
}

func (r ContainerAppEnvironmentMaintenanceConfigurationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_container_app_environment_maintenance_configuration" "import" {
  container_app_environment_id = azurerm_container_app_environment_maintenance_configuration.test.container_app_environment_id

  maintenance_window {
    day_of_week       = azurerm_container_app_environment_maintenance_configuration.test.maintenance_window.0.day_of_week
    start_hour_in_utc = azurerm_container_app_environment_maintenance_configuration.test.maintenance_window.0.start_hour_in_utc
    duration_in_hours = azurerm_container_app_environment_maintenance_configuration.test.maintenance_window.0.duration_in_hours
  }
}
`, r.basic(data))
}

func (r ContainerAppEnvironmentMaintenanceConfigurationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-CAE-%[1]d"
  location = "%[2]s"
}

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctestLAW-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_container_app_environment" "test" {
  name                       = "acctest-CAEnv%[1]d"
  resource_group_name        = azurerm_resource_group.test.name
  location                   = azurerm_resource_group.test.location
  log_analytics_workspace_id = azurerm_log_analytics_workspace.test.id
  logs_destination           = "log-analytics"

  workload_profile {
    name                  = "Consumption"
    workload_profile_type = "Consumption"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
