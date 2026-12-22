// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sreagentsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sreagents/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SreAgentConnectorResource struct{}

func TestAccSreAgentConnector_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sre_agent_connector", "test")
	r := SreAgentConnectorResource{}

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

func TestAccSreAgentConnector_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sre_agent_connector", "test")
	r := SreAgentConnectorResource{}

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

func TestAccSreAgentConnector_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sre_agent_connector", "test")
	r := SreAgentConnectorResource{}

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

func TestAccSreAgentConnector_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sre_agent_connector", "test")
	r := SreAgentConnectorResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.updated(data),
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

func (SreAgentConnectorResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := agentsconnectors.ParseConnectorID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := sreagentsclient.From(clients).ConnectorsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (SreAgentConnectorResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-srec-%[1]d"
  location = "%[2]s"
}

resource "azurerm_kusto_cluster" "test" {
  name                = "acctestsrec%[3]s"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  sku {
    name     = "Dev(No SLA)_Standard_D11_v2"
    capacity = 1
  }
}

resource "azurerm_kusto_database" "test" {
  name                = "telemetry"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  cluster_name        = azurerm_kusto_cluster.test.name
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (r SreAgentConnectorResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_sre_agent" "test" {
  name                = "acctest-srec-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_kusto_database_principal_assignment" "system_assigned" {
  name                = "acctest-srec-system-viewer-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  cluster_name        = azurerm_kusto_cluster.test.name
  database_name       = azurerm_kusto_database.test.name
  principal_id        = azurerm_sre_agent.test.identity[0].principal_id
  principal_type      = "App"
  role                = "Viewer"
  tenant_id           = azurerm_sre_agent.test.identity[0].tenant_id
}

resource "azurerm_sre_agent_connector" "test" {
  name                = "acctest-srec-%[2]d"
  sre_agent_id        = azurerm_sre_agent.test.id
  data_connector_type = "Kusto"
  data_source         = "${azurerm_kusto_cluster.test.uri}/${azurerm_kusto_database.test.name}"

  depends_on = [azurerm_kusto_database_principal_assignment.system_assigned]
}
`, r.template(data), data.RandomInteger)
}

func (r SreAgentConnectorResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_sre_agent_connector" "import" {
  name                = azurerm_sre_agent_connector.test.name
  sre_agent_id        = azurerm_sre_agent_connector.test.sre_agent_id
  data_connector_type = azurerm_sre_agent_connector.test.data_connector_type
  data_source         = azurerm_sre_agent_connector.test.data_source
}
`, r.basic(data))
}

func (r SreAgentConnectorResource) templateWithKustoAccess(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_sre_agent" "test" {
  name                = "acctest-srec-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  identity {
    type         = "SystemAssigned, UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }
}

resource "azurerm_kusto_database" "secondary" {
  name                = "secondary"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  cluster_name        = azurerm_kusto_cluster.test.name
}

resource "azurerm_kusto_database_principal_assignment" "test" {
  for_each = {
    primary   = azurerm_kusto_database.test.name
    secondary = azurerm_kusto_database.secondary.name
  }

  name                = "acctest-srec-viewer-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  cluster_name        = azurerm_kusto_cluster.test.name
  database_name       = each.value
  principal_id        = azurerm_user_assigned_identity.test.client_id
  principal_type      = "App"
  role                = "Viewer"
  tenant_id           = azurerm_user_assigned_identity.test.tenant_id
}
`, r.template(data), data.RandomInteger)
}

func (r SreAgentConnectorResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctest-srec-identity-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_sre_agent_connector" "test" {
  name                      = "acctest-srec-%[2]d"
  sre_agent_id              = azurerm_sre_agent.test.id
  data_connector_type       = "Kusto"
  data_source               = "${azurerm_kusto_cluster.test.uri}/${azurerm_kusto_database.test.name}"
  user_assigned_identity_id = azurerm_user_assigned_identity.test.id

  extended_properties_json = jsonencode({
    additionalClusters = [
      "${azurerm_kusto_cluster.test.uri}/${azurerm_kusto_database.secondary.name}"
    ]
  })

  depends_on = [azurerm_kusto_database_principal_assignment.test]
}
`, r.templateWithKustoAccess(data), data.RandomInteger)
}

func (r SreAgentConnectorResource) updated(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctest-srec-identity-updated-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_sre_agent_connector" "test" {
  name                      = "acctest-srec-%[2]d"
  sre_agent_id              = azurerm_sre_agent.test.id
  data_connector_type       = "Kusto"
  data_source               = "${azurerm_kusto_cluster.test.uri}/${azurerm_kusto_database.secondary.name}"
  user_assigned_identity_id = azurerm_user_assigned_identity.test.id

  depends_on = [azurerm_kusto_database_principal_assignment.test]
}
`, r.templateWithKustoAccess(data), data.RandomInteger)
}
