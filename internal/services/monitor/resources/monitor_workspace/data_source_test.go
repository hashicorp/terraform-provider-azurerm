// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_workspace_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

type MonitorWorkspaceDataSource struct{}

func TestAccMonitorWorkspaceDataSourceDataSource_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_monitor_workspace", "test")
	d := MonitorWorkspaceDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: d.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("id").Exists(),
			),
		},
	})
}

func TestAccMonitorWorkspaceDataSourceDataSource_privateEndpointConnection(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_monitor_workspace", "test")
	d := MonitorWorkspaceDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: d.privateEndpointConnection(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("private_endpoint_connections.#").HasValue("1"),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.id").Exists(),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.name").Exists(),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.group_ids.0").HasValue("prometheusMetrics"),
			),
		},
	})
}

func (d MonitorWorkspaceDataSource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

data "azurerm_monitor_workspace" "test" {
  name                = azurerm_monitor_workspace.test.name
  resource_group_name = azurerm_monitor_workspace.test.resource_group_name
}
`, MonitorWorkspaceResource{}.complete(data))
}

func (d MonitorWorkspaceDataSource) privateEndpointConnection(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

data "azurerm_monitor_workspace" "test" {
  name                = azurerm_monitor_workspace.test.name
  resource_group_name = azurerm_monitor_workspace.test.resource_group_name

  depends_on = [azurerm_private_endpoint.test]
}
`, MonitorWorkspaceResource{}.privateEndpointConnection(data))
}
