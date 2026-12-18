// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_workspace_approve_private_endpoint_connection_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
)

// caller requires Terraform 1.16.
// TODO: remove once terraform-plugin-testing releases support, tracked by https://github.com/hashicorp/terraform-plugin-testing/pull/685
var terraformVersion1_16_0 = version.Must(version.NewVersion("1.16.0"))

type MonitorWorkspaceApprovePrivateEndpointConnectionAction struct{}

// The action returns an error unless the connection is Pending or already Approved, so a successful apply
// shows that the connection created by the private endpoint was found and approved.
func TestAccMonitorWorkspaceApprovePrivateEndpointConnectionAction_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace_approve_private_endpoint_connection", "test")
	a := MonitorWorkspaceApprovePrivateEndpointConnectionAction{}

	acceptance.ParallelTest(t, resource.TestCase{
		PreCheck: func() { acceptance.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(terraformVersion1_16_0),
		},
		Steps: []resource.TestStep{
			{
				Config: a.basic(data),
			},
			{
				Config:  a.basic(data),
				Destroy: true,
			},
		},
	})
}

func (a MonitorWorkspaceApprovePrivateEndpointConnectionAction) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
terraform {
  required_version = ">= %[3]s"
}

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-amw-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvnet-%[1]d"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                 = "acctestsubnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/24"]
}

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-amw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

action "azurerm_monitor_workspace_approve_private_endpoint_connection" "test" {
  config {
    monitor_workspace_id = azurerm_monitor_workspace.test.id
    private_endpoint_id  = caller.id
  }
}

resource "azurerm_private_endpoint" "test" {
  name                = "acctest-pe-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  subnet_id           = azurerm_subnet.test.id

  private_service_connection {
    name                           = "acctest-psc-%[1]d"
    private_connection_resource_id = azurerm_monitor_workspace.test.id
    subresource_names              = ["prometheusMetrics"]
    is_manual_connection           = true
    request_message                = "Please approve"
  }

  lifecycle {
    action_trigger {
      events     = [after_create]
      actions    = [action.azurerm_monitor_workspace_approve_private_endpoint_connection.test]
      on_failure = halt
    }
  }
}
`, data.RandomInteger, data.Locations.Primary, terraformVersion1_16_0.String())
}
