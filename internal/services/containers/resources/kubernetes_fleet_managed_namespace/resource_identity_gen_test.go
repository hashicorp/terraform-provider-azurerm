// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func TestAccKubernetesFleetManagedNamespace_resourceIdentity(t *testing.T) {
	for _, v := range []string{"ARM_TEST_KUBERNETES_FLEET_WITH_HUB_ID", "ARM_TEST_KUBERNETES_FLEET_WITH_HUB_LOCATION"} {
		if os.Getenv(v) == "" {
			t.Skipf("Skipping as `%s` was not specified", v)
		}
	}

	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_managed_namespace", "test")
	r := KubernetesFleetManagedNamespaceResource{}

	checkedFields := map[string]struct{}{
		"name":                {},
		"fleet_name":          {},
		"resource_group_name": {},
		"subscription_id":     {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_kubernetes_fleet_managed_namespace.test", checkedFields),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_kubernetes_fleet_managed_namespace.test", tfjsonpath.New("name"), tfjsonpath.New("name")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_kubernetes_fleet_managed_namespace.test", tfjsonpath.New("fleet_name"), tfjsonpath.New("kubernetes_fleet_manager_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_kubernetes_fleet_managed_namespace.test", tfjsonpath.New("resource_group_name"), tfjsonpath.New("kubernetes_fleet_manager_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_kubernetes_fleet_managed_namespace.test", tfjsonpath.New("subscription_id"), tfjsonpath.New("kubernetes_fleet_manager_id")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, false)
}
