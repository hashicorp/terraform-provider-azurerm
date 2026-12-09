// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package web_app_set_slot_distribution_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
)

type WebAppSetSlotDistributionAction struct{}

func TestAccWebAppSetSlotDistributionAction_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_web_app_set_slot_distribution", "test")
	a := WebAppSetSlotDistributionAction{}

	acceptance.ParallelTest(t, resource.TestCase{
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: a.twoSlots(data), // first set up the app + slots
			},
			{
				Config: a.basicSingleRule(data), // apply the action with a rule
				Check:  data.CheckWithClientForResource(a.checkValidRuleExist, "azurerm_linux_web_app.test"),
			},
			{
				Config: a.removeAllRules(data), // apply action removing rules, required for `destroy` success
			},
		},
	})
}

func TestAccWebAppSetSlotDistributionAction_multiRule(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_web_app_set_slot_distribution", "test")
	a := WebAppSetSlotDistributionAction{}

	acceptance.ParallelTest(t, resource.TestCase{
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: a.twoSlots(data), // first set up the app + slots
			},
			{
				Config: a.changeStepMultiRule(data), // apply the action with multiple rules
				Check:  data.CheckWithClientForResource(a.checkValidRuleExist, "azurerm_linux_web_app.test"),
			},
			{
				Config: a.removeAllRules(data), // apply action removing rules, required for `destroy` success
			},
		},
	})
}

func (WebAppSetSlotDistributionAction) checkValidRuleExist(ctx context.Context, clients sdk.ClientProvider, state *terraform.InstanceState) error {
	id, err := commonids.ParseWebAppID(state.ID)
	if err != nil {
		return err
	}

	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}

	client := appserviceclient.From(clients).WebAppsClient

	resp, err := client.GetConfiguration(ctx, *id)
	if err != nil {
		return fmt.Errorf("retrieving configuration for App ID %s: %+v", id, err)
	}
	if resp.Model == nil || resp.Model.Properties == nil {
		return fmt.Errorf("retrieving properties for App ID %s", id)
	}
	rulesPtr := resp.Model.Properties.Experiments.RampUpRules
	if rulesPtr == nil || len(*rulesPtr) == 0 {
		return fmt.Errorf("no rules found in App ID %s", id)
	}
	ruleName := (*rulesPtr)[0].Name
	// check that at least the first rule has a name set
	if ruleName == nil || len(*ruleName) == 0 {
		return fmt.Errorf("no valid rule name found in App ID %s", id)
	}

	return nil
}

func (a WebAppSetSlotDistributionAction) removeAllRules(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "terraform_data" "action_remove_trigger" {
  input = "only_to_trigger_remove_action"
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.azurerm_web_app_set_slot_distribution.remove]
    }
  }
}

action "azurerm_web_app_set_slot_distribution" "remove" {
  config {
    app_service_id = azurerm_linux_web_app.test.id
  }
}
`, a.twoSlots(data))
}

func (a WebAppSetSlotDistributionAction) basicSingleRule(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "terraform_data" "action_set_trigger" {
  input = "only_to_trigger_set_action"
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.azurerm_web_app_set_slot_distribution.test]
    }
  }
}

action "azurerm_web_app_set_slot_distribution" "test" {
  config {
    app_service_id = azurerm_linux_web_app.test.id
    slot_rule {
      hostname           = azurerm_linux_web_app_slot.test1.default_hostname
      rule_name          = azurerm_linux_web_app_slot.test1.name
      reroute_percentage = 10
    }
  }
}
`, a.twoSlots(data))
}

func (a WebAppSetSlotDistributionAction) changeStepMultiRule(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "terraform_data" "action_set_trigger" {
  input = "only_to_trigger_set_action"
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.azurerm_web_app_set_slot_distribution.test]
    }
  }
}

action "azurerm_web_app_set_slot_distribution" "test" {
  config {
    app_service_id = azurerm_linux_web_app.test.id
    slot_rule {
      hostname                = azurerm_linux_web_app_slot.test1.default_hostname
      rule_name               = azurerm_linux_web_app_slot.test1.name
      reroute_percentage      = 10
      change_step             = 1
      change_interval_minutes = 1
      min_reroute_percentage  = 5
      max_reroute_percentage  = 20
    }
    slot_rule {
      hostname           = azurerm_linux_web_app_slot.test2.default_hostname
      rule_name          = azurerm_linux_web_app_slot.test2.name
      reroute_percentage = 2.2
    }
  }
}
`, a.twoSlots(data))
}

func (a WebAppSetSlotDistributionAction) twoSlots(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_linux_web_app_slot" "test1" {
  name           = "acctestWAS-1-%[2]d"
  app_service_id = azurerm_linux_web_app.test.id

  site_config {}
}

resource "azurerm_linux_web_app_slot" "test2" {
  name           = "acctestWAS-2-%[2]d"
  app_service_id = azurerm_linux_web_app.test.id

  site_config {}
}
`, a.template(data), data.RandomInteger)
}

func (WebAppSetSlotDistributionAction) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-slotdist-%[1]d"
  location = "%[2]s"
}

resource "azurerm_service_plan" "test" {
  name                = "acctestASP-WAS-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  os_type             = "Linux"
  sku_name            = "S1"
}

resource "azurerm_linux_web_app" "test" {
  name                = "acctestWA-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  service_plan_id     = azurerm_service_plan.test.id

  site_config {}
}
`, data.RandomInteger, data.Locations.Primary)
}
