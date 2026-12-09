// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_mover_job_definition_test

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

func TestAccStorageMoverJobDefinition_list(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_mover_job_definition", "testlist")
	r := StorageMoverJobDefinitionResource{}
	resourceName := fmt.Sprintf("acctest-sjd-%d", data.RandomInteger)
	projectName := fmt.Sprintf("acctest-sp-%d", data.RandomInteger)
	storageMoverName := fmt.Sprintf("acctest-ssm-%d", data.RandomInteger)
	resourceGroupName := fmt.Sprintf("acctestRG-%d", data.RandomInteger)

	acceptance.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{Config: r.basic(data)},
			{
				Query:  true,
				Config: r.listQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("azurerm_storage_mover_job_definition.list", 1),
					querycheck.ExpectIdentity("azurerm_storage_mover_job_definition.list", map[string]knownvalue.Check{
						"name":                knownvalue.StringExact(resourceName),
						"project_name":        knownvalue.StringExact(projectName),
						"resource_group_name": knownvalue.StringExact(resourceGroupName),
						"storage_mover_name":  knownvalue.StringExact(storageMoverName),
						"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
					}),
				},
			},
		},
	})
}

func (r StorageMoverJobDefinitionResource) listQuery() string {
	return `
list "azurerm_storage_mover_job_definition" "list" {
  provider = azurerm
  config {
    storage_mover_project_id = azurerm_storage_mover_project.test.id
  }
}
`
}
