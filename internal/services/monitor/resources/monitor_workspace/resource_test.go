// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_workspace_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/monitor/2023-04-03/azuremonitorworkspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MonitorWorkspaceResource struct{}

func TestAccMonitorWorksparkspace_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("query_endpoint").IsNotEmpty(),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorWorksparkspace_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}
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

func TestAccMonitorWorksparkspace_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorWorksparkspace_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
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

func TestAccMonitorWorksparkspace_publicNetworkAccess(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.publicNetworkAccessDisabled(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorWorksparkspace_privateEndpointConnection(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_workspace", "test")
	r := MonitorWorkspaceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.privateEndpointConnection(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			// the connection is created by the private endpoint after the workspace, so it only appears in the resource's state on refresh
			RefreshState: true,
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("private_endpoint_connections.#").HasValue("1"),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.id").Exists(),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.name").Exists(),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.group_ids.#").HasValue("1"),
				check.That(data.ResourceName).Key("private_endpoint_connections.0.group_ids.0").HasValue("prometheusMetrics"),
			),
		},
		data.ImportStep(),
	})
}

func (r MonitorWorkspaceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := azuremonitorworkspaces.ParseAccountID(state.ID)
	if err != nil {
		return nil, err
	}

	client := monitorclient.From(clients).WorkspacesClient
	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r MonitorWorkspaceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%d"
  location = "%s"
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mamw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
}
`, template, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_workspace" "import" {
  name                = azurerm_monitor_workspace.test.name
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
}
`, config, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mamw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
  tags = {
    key = "value"
  }
}
`, template, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) update(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mamw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
  tags = {
    key2 = "value2"
  }
}
`, template, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) publicNetworkAccessDisabled(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mamw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"

  public_network_access_enabled = false
}
`, template, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorWorkspaceResource) privateEndpointConnection(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mamw-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%[2]d"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                 = "acctest-subnet-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/24"]
}

resource "azurerm_private_endpoint" "test" {
  name                = "acctest-pe-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  subnet_id           = azurerm_subnet.test.id

  private_service_connection {
    name                           = "acctest-psc-%[2]d"
    private_connection_resource_id = azurerm_monitor_workspace.test.id
    subresource_names              = ["prometheusMetrics"]
    is_manual_connection           = true
    request_message                = "acctest"
  }
}
`, template, data.RandomInteger)
}
