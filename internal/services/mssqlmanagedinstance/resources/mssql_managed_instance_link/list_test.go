// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccMssqlManagedInstanceLink_list(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

	resource.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInitWithTestName(context.Background(), t.Name(), "azurerm"),
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "=0.13.1",
				Source:            "registry.terraform.io/hashicorp/time",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
			},
			{
				Query:  true,
				Config: r.basicQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("azurerm_mssql_managed_instance_link.list", 1),
					querycheck.ExpectIdentity("azurerm_mssql_managed_instance_link.list", map[string]knownvalue.Check{
						"name":                  knownvalue.StringExact(fmt.Sprintf("acctest-link-%d", data.RandomInteger)),
						"managed_instance_name": knownvalue.StringExact(fmt.Sprintf("acctestsqlserver%d", data.RandomInteger)),
						"resource_group_name":   knownvalue.StringExact(fmt.Sprintf("acctestRG-sql-%d", data.RandomInteger)),
						"subscription_id":       knownvalue.StringExact(data.Subscriptions.Primary),
					}),
				},
			},
		},
	})
}

func (MssqlManagedInstanceLinkResource) basicQuery() string {
	return `
list "azurerm_mssql_managed_instance_link" "list" {
  provider = azurerm
  config {
    managed_instance_id = azurerm_mssql_managed_instance_link.test.managed_instance_id
  }
}
`
}
