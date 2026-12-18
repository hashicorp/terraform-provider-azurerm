// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccMssqlManagedDatabaseSensitivityLabel_listByManagedDatabaseID(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

	resource.Test(t, resource.TestCase{
		PreCheck: func() { acceptance.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "=0.13.1",
				Source:            "registry.terraform.io/hashicorp/time",
			},
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInitWithTestName(t.Context(), t.Name(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.basicList(data),
			},
			{
				Query:  true,
				Config: r.listQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("azurerm_mssql_managed_database_sensitivity_label.list", 3),
					querycheck.ExpectIdentity("azurerm_mssql_managed_database_sensitivity_label.list", map[string]knownvalue.Check{
						"column_name":              knownvalue.StringExact("EmailAddress"),
						"database_name":            knownvalue.StringExact(fmt.Sprintf("acctest-db-%d", data.RandomInteger)),
						"managed_instance_name":    knownvalue.StringExact(fmt.Sprintf("acctestsqlmi%d", data.RandomInteger)),
						"resource_group_name":      knownvalue.StringExact(fmt.Sprintf("acctestRG-sqlmi-%d", data.RandomInteger)),
						"schema_name":              knownvalue.StringExact("SalesLT"),
						"sensitivity_label_source": knownvalue.StringExact("current"),
						"subscription_id":          knownvalue.StringExact(data.Subscriptions.Primary),
						"table_name":               knownvalue.StringExact("Customer"),
					}),
				},
			},
		},
	})
}

func (r MssqlManagedDatabaseSensitivityLabelResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "test" {
  count = 3

  column_name         = ["EmailAddress", "FirstName", "LastName"][count.index]
  managed_database_id = azurerm_mssql_managed_database.test.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  information_type    = ["Email", "Name", "Name"][count.index]
  label_name          = ["Confidential", "Confidential", null][count.index]

  depends_on = [
    azurerm_resource_deployment_script_azure_power_shell.test,
  ]
}
`, r.template(data))
}

func (MssqlManagedDatabaseSensitivityLabelResource) listQuery() string {
	return `
list "azurerm_mssql_managed_database_sensitivity_label" "list" {
  provider         = azurerm
  include_resource = true
  config {
    managed_database_id = azurerm_mssql_managed_database.test.id
  }
}
`
}
