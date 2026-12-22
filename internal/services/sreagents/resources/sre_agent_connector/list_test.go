// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
)

func TestAccSreAgentConnector_list_basic(t *testing.T) {
	r := SreAgentConnectorResource{}
	listResourceAddress := "azurerm_sre_agent_connector.list"

	data := acceptance.BuildTestData(t, "azurerm_sre_agent_connector", "test")

	acceptance.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: r.basicList(data),
			},
			{
				Query:  true,
				Config: r.basicQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listResourceAddress, 2),
					querycheck.ExpectIdentity(listResourceAddress, map[string]knownvalue.Check{
						"agent_name":          knownvalue.StringExact(fmt.Sprintf("acctest-srec-%d", data.RandomInteger)),
						"name":                knownvalue.StringExact(fmt.Sprintf("acctest-srec-%[1]d", data.RandomInteger)),
						"resource_group_name": knownvalue.StringExact(fmt.Sprintf("acctest-rg-srec-%d", data.RandomInteger)),
						"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
					}),
				},
			},
		},
	})
}

func (r SreAgentConnectorResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_kusto_database" "second" {
  name                = "second"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  cluster_name        = azurerm_kusto_cluster.test.name
}

resource "azurerm_kusto_database_principal_assignment" "second" {
  name                = "acctest-srec-system-viewer-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  cluster_name        = azurerm_kusto_cluster.test.name
  database_name       = azurerm_kusto_database.second.name
  principal_id        = azurerm_sre_agent.test.identity[0].principal_id
  principal_type      = "App"
  role                = "Viewer"
  tenant_id           = azurerm_sre_agent.test.identity[0].tenant_id
}

resource "azurerm_sre_agent_connector" "second" {
  name                = "acctest-srec2-%[2]d"
  sre_agent_id        = azurerm_sre_agent.test.id
  data_connector_type = "Kusto"
  data_source         = "${azurerm_kusto_cluster.test.uri}/${azurerm_kusto_database.second.name}"

  depends_on = [azurerm_kusto_database_principal_assignment.second]
}
`, r.basic(data), data.RandomInteger)
}

func (SreAgentConnectorResource) basicQuery() string {
	return `
list "azurerm_sre_agent_connector" "list" {
  provider = azurerm
  config {
    sre_agent_id = azurerm_sre_agent.test.id
  }
}
`
}
