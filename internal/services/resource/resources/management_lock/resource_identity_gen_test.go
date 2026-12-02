// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package management_lock_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func TestAccManagementLock_resourceIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_management_lock", "test")
	r := ManagementLockResource{}

	checkedFields := map[string]struct{}{
		"name":  {},
		"scope": {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.resourceGroupReadOnlyBasic(data),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_management_lock.test", checkedFields),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_management_lock.test", tfjsonpath.New("name"), tfjsonpath.New("name")),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_management_lock.test", tfjsonpath.New("scope"), tfjsonpath.New("scope")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, false)
}
