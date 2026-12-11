// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func TestAccCognitiveAccountCapabilityHostAgents_resourceIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_capability_host_agents", "test")
	r := CognitiveAccountCapabilityHostAgentsResource{}

	checkedFields := map[string]struct{}{
		"name":                {},
		"account_name":        {},
		"resource_group_name": {},
		"subscription_id":     {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_cognitive_account_capability_host_agents.test", checkedFields),
				statecheck.ExpectIdentityValue("azurerm_cognitive_account_capability_host_agents.test", tfjsonpath.New("name"), knownvalue.StringExact("default")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_cognitive_account_capability_host_agents.test", tfjsonpath.New("account_name"), tfjsonpath.New("cognitive_account_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_cognitive_account_capability_host_agents.test", tfjsonpath.New("resource_group_name"), tfjsonpath.New("cognitive_account_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_cognitive_account_capability_host_agents.test", tfjsonpath.New("subscription_id"), tfjsonpath.New("cognitive_account_id")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, false)
}
