// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard_grafana_managed_private_endpoint_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dashboard/2025-08-01/managedprivateendpointmodels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dashboardclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dashboard/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DashboardGrafanaManagedPrivateEndpointResource struct{}

func TestAccDashboardGrafanaManagedPrivateEndpoint_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana_managed_private_endpoint", "test")
	r := DashboardGrafanaManagedPrivateEndpointResource{}
	data.ResourceSequentialRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccDashboardGrafanaManagedPrivateEndpoint_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana_managed_private_endpoint", "test")
	r := DashboardGrafanaManagedPrivateEndpointResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDashboardGrafanaManagedPrivateEndpoint_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana_managed_private_endpoint", "test")
	r := DashboardGrafanaManagedPrivateEndpointResource{}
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

func TestAccDashboardGrafanaManagedPrivateEndpoint_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana_managed_private_endpoint", "test")
	r := DashboardGrafanaManagedPrivateEndpointResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDashboardGrafanaManagedPrivateEndpoint_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana_managed_private_endpoint", "test")
	r := DashboardGrafanaManagedPrivateEndpointResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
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

func (r DashboardGrafanaManagedPrivateEndpointResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := managedprivateendpointmodels.ParseManagedPrivateEndpointID(state.ID)
	if err != nil {
		return nil, err
	}

	client := dashboardclient.From(clients).ManagedPrivateEndpointsClient
	resp, err := client.ManagedPrivateEndpointsGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r DashboardGrafanaManagedPrivateEndpointResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%d"
  location = "%s"
}

resource "azurerm_dashboard_grafana" "test" {
  name                  = "a-dg-%d"
  resource_group_name   = azurerm_resource_group.test.name
  location              = azurerm_resource_group.test.location
  grafana_major_version = "13"
}

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r DashboardGrafanaManagedPrivateEndpointResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
				%s

resource "azurerm_dashboard_grafana_managed_private_endpoint" "test" {
  grafana_id                   = azurerm_dashboard_grafana.test.id
  name                         = "acctest-mpe-%d"
  location                     = azurerm_dashboard_grafana.test.location
  private_link_resource_id     = azurerm_monitor_workspace.test.id
  group_ids                    = ["prometheusMetrics"]
  private_link_resource_region = azurerm_dashboard_grafana.test.location
}
`, template, data.RandomIntOfLength(8))
}

func (r DashboardGrafanaManagedPrivateEndpointResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
			%s

resource "azurerm_dashboard_grafana_managed_private_endpoint" "import" {
  grafana_id               = azurerm_dashboard_grafana_managed_private_endpoint.test.grafana_id
  name                     = azurerm_dashboard_grafana_managed_private_endpoint.test.name
  location                 = azurerm_dashboard_grafana_managed_private_endpoint.test.location
  private_link_resource_id = azurerm_dashboard_grafana_managed_private_endpoint.test.private_link_resource_id
}
`, config)
}

func (r DashboardGrafanaManagedPrivateEndpointResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
			%s

resource "azurerm_dashboard_grafana_managed_private_endpoint" "test" {
  grafana_id                   = azurerm_dashboard_grafana.test.id
  name                         = "acctest-mpe-%d"
  location                     = azurerm_dashboard_grafana.test.location
  private_link_resource_id     = azurerm_monitor_workspace.test.id
  group_ids                    = ["prometheusMetrics"]
  private_link_resource_region = azurerm_dashboard_grafana.test.location

  tags = {
    key = "value"
  }

  request_message = "please approve"

  private_link_service_url = "sub.example.com"
}
`, template, data.RandomIntOfLength(8))
}

func (r DashboardGrafanaManagedPrivateEndpointResource) update(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
			%s

resource "azurerm_dashboard_grafana_managed_private_endpoint" "test" {
  grafana_id                   = azurerm_dashboard_grafana.test.id
  name                         = "acctest-mpe-%d"
  location                     = azurerm_dashboard_grafana.test.location
  private_link_resource_id     = azurerm_monitor_workspace.test.id
  group_ids                    = ["prometheusMetrics"]
  private_link_resource_region = azurerm_dashboard_grafana.test.location

  tags = {
    key2 = "value2"
  }

  request_message = "please approve"

  private_link_service_url = "sub.my-domain.com"
}
`, template, data.RandomIntOfLength(8))
}
