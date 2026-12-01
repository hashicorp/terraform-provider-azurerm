// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func testAccMssqlManagedInstanceLink_resourceIdentity(t *testing.T) {
	for _, v := range []string{"ARM_TEST_MSSQL_MI_LINK_MANAGED_INSTANCE_ID", "ARM_TEST_MSSQL_MI_LINK_PARTNER_ENDPOINT", "ARM_TEST_MSSQL_MI_LINK_PARTNER_AVAILABILITY_GROUP_NAME", "ARM_TEST_MSSQL_MI_LINK_DATABASE_NAME"} {
		if os.Getenv(v) == "" {
			t.Skipf("Skipping as `%s` was not specified", v)
		}
	}

	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

	checkedFields := map[string]struct{}{
		"name":                  {},
		"managed_instance_name": {},
		"resource_group_name":   {},
		"subscription_id":       {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_mssql_managed_instance_link.test", checkedFields),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_mssql_managed_instance_link.test", tfjsonpath.New("name"), tfjsonpath.New("name")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_mssql_managed_instance_link.test", tfjsonpath.New("managed_instance_name"), tfjsonpath.New("managed_instance_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_mssql_managed_instance_link.test", tfjsonpath.New("resource_group_name"), tfjsonpath.New("managed_instance_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_mssql_managed_instance_link.test", tfjsonpath.New("subscription_id"), tfjsonpath.New("managed_instance_id")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, true)
}
