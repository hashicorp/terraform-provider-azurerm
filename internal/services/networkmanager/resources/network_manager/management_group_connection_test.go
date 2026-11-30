// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkmanagerconnections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkmanagerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/networkmanager/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkManagerManagementGroupConnectionResource struct{}

func testAccNetworkManagerManagementGroupConnection_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_management_group_connection", "test")
	r := NetworkManagerManagementGroupConnectionResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		// https://learn.microsoft.com/azure/virtual-network-manager/concept-network-manager-scope#cross-tenant-scope
		// connection_state shows if the cross-tenant connection is established.
		// Since we test in a single tenant, we can skip this validation.
		data.ImportStep("connection_state"),
	})
}

func testAccNetworkManagerManagementGroupConnection_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_management_group_connection", "test")
	r := NetworkManagerManagementGroupConnectionResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func testAccNetworkManagerManagementGroupConnection_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_management_group_connection", "test")
	r := NetworkManagerManagementGroupConnectionResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("connection_state"),
	})
}

func testAccNetworkManagerManagementGroupConnection_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_management_group_connection", "test")
	r := NetworkManagerManagementGroupConnectionResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("connection_state"),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("connection_state"),
	})
}

func (r NetworkManagerManagementGroupConnectionResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := networkmanagerconnections.ParseProviders2NetworkManagerConnectionID(state.ID)
	if err != nil {
		return nil, err
	}

	client := networkmanagerclient.From(clients).NetworkManagerConnections
	resp, err := client.ManagementGroupNetworkManagerConnectionsGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r NetworkManagerManagementGroupConnectionResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_management_group" "test" {
}

resource "azurerm_management_group_subscription_association" "test" {
  management_group_id = azurerm_management_group.test.id
  subscription_id     = data.azurerm_subscription.alt.id
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-network-manager-%d"
  location = "%s"
}

data "azurerm_subscription" "alt" {
  subscription_id = %q
}

data "azurerm_subscription" "current" {
}

data "azurerm_client_config" "current" {
}

resource "azurerm_role_assignment" "network_contributor" {
  scope                = azurerm_management_group.test.id
  role_definition_name = "Network Contributor"
  principal_id         = data.azurerm_client_config.current.object_id
}

resource "azurerm_network_manager" "test" {
  name                = "acctest-networkmanager-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  scope {
    subscription_ids = [data.azurerm_subscription.current.id]
  }
  scope_accesses = ["SecurityAdmin"]
  depends_on     = [azurerm_role_assignment.network_contributor]
}
`, data.RandomInteger, data.Locations.Primary, os.Getenv("ARM_SUBSCRIPTION_ID_ALT"))
}

func (r NetworkManagerManagementGroupConnectionResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_management_group_connection" "test" {
  name                = "acctest-nmmgc-%d"
  management_group_id = azurerm_management_group.test.id
  network_manager_id  = azurerm_network_manager.test.id
}
`, template, data.RandomInteger)
}

func (r NetworkManagerManagementGroupConnectionResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_management_group_connection" "import" {
  name                = azurerm_network_manager_management_group_connection.test.name
  management_group_id = azurerm_network_manager_management_group_connection.test.management_group_id
  network_manager_id  = azurerm_network_manager_management_group_connection.test.network_manager_id
}
`, config)
}

func (r NetworkManagerManagementGroupConnectionResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_management_group_connection" "test" {
  name                = "acctest-nmmgc-%d"
  management_group_id = azurerm_management_group.test.id
  network_manager_id  = azurerm_network_manager.test.id
  description         = "complete"
}
`, template, data.RandomInteger)
}

func (r NetworkManagerManagementGroupConnectionResource) update(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_management_group_connection" "test" {
  name                = "acctest-nmmgc-%d"
  management_group_id = azurerm_management_group.test.id
  network_manager_id  = azurerm_network_manager.test.id
  description         = "update"
}
`, template, data.RandomInteger)
}
