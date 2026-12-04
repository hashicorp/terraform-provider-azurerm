// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard_grafana_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dashboard/2025-08-01/managedgrafanas"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dashboardclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dashboard/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DashboardGrafanaResource struct{}

func TestAccDashboardGrafana_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
	data.ResourceSequentialRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.regression(data),
		},
	}, "")
}

func TestAccDashboardGrafana_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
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

func TestAccDashboardGrafana_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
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

func TestAccDashboardGrafana_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("smtp.0.password"),
	})
}

func TestAccDashboardGrafana_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("smtp.0.password"),
		{
			Config: r.update(data, "value2"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("smtp.0.password"),
		{
			// regression test step for https://github.com/hashicorp/terraform-provider-azurerm/issues/30527
			// changing only `tags` to confirm `smtp` config is resubmitted with its password intact
			Config: r.update(data, "value3"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("smtp.0.password"),
	})
}

func TestAccDashboardGrafana_withSize(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.withSize(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDashboardGrafana_preflightPlan(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_dashboard_grafana", "test")
	r := DashboardGrafanaResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:             r.preflightPlan(data),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
	})
}

func (r DashboardGrafanaResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := managedgrafanas.ParseGrafanaID(state.ID)
	if err != nil {
		return nil, err
	}

	client := dashboardclient.From(clients).GrafanaResourceClient
	resp, err := client.GrafanaGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r DashboardGrafanaResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%d"
  location = "%s"
}

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mw-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r DashboardGrafanaResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
				%s

resource "azurerm_dashboard_grafana" "test" {
  name                  = "a-dg-%d"
  resource_group_name   = azurerm_resource_group.test.name
  location              = azurerm_resource_group.test.location
  grafana_major_version = "13"
}
`, template, data.RandomInteger)
}

func (r DashboardGrafanaResource) withSize(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
				%s

resource "azurerm_dashboard_grafana" "test" {
  name                  = "a-dg-%d"
  resource_group_name   = azurerm_resource_group.test.name
  location              = azurerm_resource_group.test.location
  grafana_major_version = "13"

  sku      = "Standard"
  sku_size = "X1"
}
`, template, data.RandomInteger)
}

func (r DashboardGrafanaResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
			%s

resource "azurerm_dashboard_grafana" "import" {
  name                  = azurerm_dashboard_grafana.test.name
  resource_group_name   = azurerm_dashboard_grafana.test.resource_group_name
  location              = azurerm_dashboard_grafana.test.location
  grafana_major_version = "13"
}
`, config)
}

func (r DashboardGrafanaResource) regression(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
			%[1]s
resource "azurerm_user_assigned_identity" "test" {
  name                = "a-uid-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_dashboard_grafana" "test" {
  name                              = "a-dg-%[2]d"
  resource_group_name               = azurerm_resource_group.test.name
  location                          = azurerm_resource_group.test.location
  api_key_enabled                   = true
  deterministic_outbound_ip_enabled = true
  public_network_access_enabled     = false
  grafana_major_version             = "13"
  smtp {
    enabled          = true
    host             = "localhost:25"
    user             = "user"
    password         = "password"
    from_address     = "admin@grafana.localhost"
    from_name        = "Grafana"
    start_tls_policy = "OpportunisticStartTLS"
  }

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }

  azure_monitor_workspace_integrations {
    resource_id = azurerm_monitor_workspace.test.id
  }

  tags = {
    key = "value"
  }
}
`, template, data.RandomInteger)
}

func (r DashboardGrafanaResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
			%[1]s
resource "azurerm_user_assigned_identity" "test" {
  name                = "a-uid-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_dashboard_grafana" "test" {
  name                                         = "a-dg-%[2]d"
  resource_group_name                          = azurerm_resource_group.test.name
  location                                     = azurerm_resource_group.test.location
  api_key_enabled                              = true
  csrf_always_check                            = true
  deterministic_outbound_ip_enabled            = true
  public_network_access_enabled                = false
  snapshot_external_enabled                    = true
  unified_alerting_screenshots_capture_enabled = true
  grafana_major_version                        = "13"
  smtp {
    enabled          = true
    host             = "localhost:25"
    user             = "user"
    password         = "password"
    from_address     = "admin@grafana.localhost"
    from_name        = "Grafana"
    start_tls_policy = "OpportunisticStartTLS"
  }

  users {
    editors_can_admin = true
    viewers_can_edit  = true
  }

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }

  azure_monitor_workspace_integrations {
    resource_id = azurerm_monitor_workspace.test.id
  }

  tags = {
    key = "value"
  }
}
`, template, data.RandomInteger)
}

func (r DashboardGrafanaResource) update(data acceptance.TestData, tagValue string) string {
	template := r.template(data)
	return fmt.Sprintf(`
			%s

resource "azurerm_monitor_workspace" "test2" {
  name                = "acctest-mw2-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_dashboard_grafana" "test" {
  name                                         = "a-dg-%d"
  resource_group_name                          = azurerm_resource_group.test.name
  location                                     = azurerm_resource_group.test.location
  csrf_always_check                            = true
  snapshot_external_enabled                    = true
  unified_alerting_screenshots_capture_enabled = true
  grafana_major_version                        = "13"

  identity {
    type = "SystemAssigned"
  }

  azure_monitor_workspace_integrations {
    resource_id = azurerm_monitor_workspace.test.id
  }

  azure_monitor_workspace_integrations {
    resource_id = azurerm_monitor_workspace.test2.id
  }

  smtp {
    enabled          = true
    host             = "localhost:26"
    user             = "user"
    password         = "password"
    from_address     = "admin@grafana.localhost"
    from_name        = "Grafana"
    start_tls_policy = "OpportunisticStartTLS"
  }

  users {
    editors_can_admin = false
    viewers_can_edit  = true
  }

  tags = {
    key2 = %q
  }
}
`, template, data.RandomInteger, data.RandomInteger, tagValue)
}

func (r DashboardGrafanaResource) preflightPlan(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    enhanced_validation {
      preflight_enabled = true
    }
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[2]d"
  location = "%[1]s"
}

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-mw-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_user_assigned_identity" "test" {
  name                = "a-uid-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_dashboard_grafana" "test" {
  name                              = "a-dg-%[2]d"
  resource_group_name               = azurerm_resource_group.test.name
  location                          = azurerm_resource_group.test.location
  api_key_enabled                   = true
  deterministic_outbound_ip_enabled = true
  public_network_access_enabled     = false
  grafana_major_version             = "13"
  smtp {
    enabled          = true
    host             = "localhost:25"
    user             = "user"
    password         = "password"
    from_address     = "admin@grafana.localhost"
    from_name        = "Grafana"
    start_tls_policy = "OpportunisticStartTLS"
  }

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }

  tags = {
    key = "value"
  }
}
`, data.Locations.Primary, data.RandomInteger)
}
