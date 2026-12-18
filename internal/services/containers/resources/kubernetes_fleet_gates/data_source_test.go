// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_gates_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

func TestAccKubernetesFleetGatesDataSource_empty(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_kubernetes_fleet_gates", "test")

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = %[2]q
}

resource "azurerm_kubernetes_fleet_manager" "test" {
  name                = "acctestfleet-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

data "azurerm_kubernetes_fleet_gates" "test" {
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
}
`, data.RandomInteger, data.Locations.Primary),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("gates.#").HasValue("0"),
			),
		},
	})
}

func TestAccKubernetesFleetGatesDataSource_existing(t *testing.T) {
	fleetID := os.Getenv("ARM_TEST_KUBERNETES_FLEET_WITH_GATES_ID")
	if fleetID == "" {
		t.Skip("ARM_TEST_KUBERNETES_FLEET_WITH_GATES_ID must identify a fleet with at least one gate")
	}

	data := acceptance.BuildTestData(t, "data.azurerm_kubernetes_fleet_gates", "test")
	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_kubernetes_fleet_gates" "test" {
  kubernetes_fleet_manager_id = %q
}
`, fleetID),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("gates.0.id").IsNotEmpty(),
				check.That(data.ResourceName).Key("gates.0.name").IsNotEmpty(),
				check.That(data.ResourceName).Key("gates.0.gate_type").IsNotEmpty(),
				check.That(data.ResourceName).Key("gates.0.state").IsNotEmpty(),
				check.That(data.ResourceName).Key("gates.0.target_id").IsNotEmpty(),
			),
		},
	})
}
