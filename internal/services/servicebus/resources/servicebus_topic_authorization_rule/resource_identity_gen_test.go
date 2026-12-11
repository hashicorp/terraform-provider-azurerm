// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_topic_authorization_rule_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func TestAccServicebusTopicAuthorizationRule_resourceIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_servicebus_topic_authorization_rule", "test")
	r := ServicebusTopicAuthorizationRuleResource{}

	checkedFields := map[string]struct{}{
		"name":                {},
		"namespace_name":      {},
		"resource_group_name": {},
		"subscription_id":     {},
		"topic_name":          {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.base(data, true, true, true),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_servicebus_topic_authorization_rule.test", checkedFields),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_servicebus_topic_authorization_rule.test", tfjsonpath.New("name"), tfjsonpath.New("name")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_servicebus_topic_authorization_rule.test", tfjsonpath.New("namespace_name"), tfjsonpath.New("topic_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_servicebus_topic_authorization_rule.test", tfjsonpath.New("resource_group_name"), tfjsonpath.New("topic_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_servicebus_topic_authorization_rule.test", tfjsonpath.New("subscription_id"), tfjsonpath.New("topic_id")),
				customstatecheck.ExpectStateContainsIdentityValueAtPath("azurerm_servicebus_topic_authorization_rule.test", tfjsonpath.New("topic_name"), tfjsonpath.New("topic_id")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, false)
}
