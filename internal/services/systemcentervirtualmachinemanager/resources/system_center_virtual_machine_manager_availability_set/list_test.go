// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package system_center_virtual_machine_manager_availability_set_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccSystemCenterVirtualMachineManagerAvailabilitySet_list_basic(t *testing.T) {
	if os.Getenv("ARM_TEST_CUSTOM_LOCATION_ID") == "" || os.Getenv("ARM_TEST_FQDN") == "" || os.Getenv("ARM_TEST_USERNAME") == "" || os.Getenv("ARM_TEST_PASSWORD") == "" {
		t.Skip("Skipping as one of `ARM_TEST_CUSTOM_LOCATION_ID`, `ARM_TEST_FQDN`, `ARM_TEST_USERNAME`, `ARM_TEST_PASSWORD` was not specified")
	}
	r := SystemCenterVirtualMachineManagerAvailabilitySetResource{}
	listResourceAddress := "azurerm_system_center_virtual_machine_manager_availability_set.list"

	data := acceptance.BuildTestData(t, "azurerm_system_center_virtual_machine_manager_availability_set", "testlist")

	acceptance.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.basicList(data),
			},
			{
				Query:  true,
				Config: r.basicQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLengthAtLeast(listResourceAddress, 2),
				},
			},
			{
				Query:  true,
				Config: r.basicQueryByResourceGroupName(data),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listResourceAddress, 2),
				},
			},
		},
	})
}

func (r SystemCenterVirtualMachineManagerAvailabilitySetResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_system_center_virtual_machine_manager_availability_set" "test" {
  count = 2

  name                                            = "acctest-scvmmas-${count.index}-%d"
  resource_group_name                             = azurerm_resource_group.test.name
  location                                        = azurerm_resource_group.test.location
  custom_location_id                              = azurerm_system_center_virtual_machine_manager_server.test.custom_location_id
  system_center_virtual_machine_manager_server_id = azurerm_system_center_virtual_machine_manager_server.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r SystemCenterVirtualMachineManagerAvailabilitySetResource) basicQuery() string {
	return `
list "azurerm_system_center_virtual_machine_manager_availability_set" "list" {
  provider = azurerm
  config {}
}
`
}

func (r SystemCenterVirtualMachineManagerAvailabilitySetResource) basicQueryByResourceGroupName(data acceptance.TestData) string {
	return fmt.Sprintf(`
list "azurerm_system_center_virtual_machine_manager_availability_set" "list" {
  provider = azurerm
  config {
    resource_group_name = "acctestrg-scvmmas-%d"
  }
}
`, data.RandomInteger)
}
