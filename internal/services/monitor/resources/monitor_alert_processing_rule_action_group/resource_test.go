// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_alert_processing_rule_action_group_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/alertsmanagement/2021-08-08/alertprocessingrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MonitorAlertProcessingRuleActionGroupResource struct{}

func TestAccMonitorAlertProcessingRuleActionGroup_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_alert_processing_rule_action_group", "test")
	r := MonitorAlertProcessingRuleActionGroupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorAlertProcessingRuleActionGroup_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_alert_processing_rule_action_group", "test")
	r := MonitorAlertProcessingRuleActionGroupResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccMonitorAlertProcessingRuleActionGroup_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_alert_processing_rule_action_group", "test")
	r := MonitorAlertProcessingRuleActionGroupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorAlertProcessingRuleActionGroup_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_alert_processing_rule_action_group", "test")
	r := MonitorAlertProcessingRuleActionGroupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorAlertProcessingRuleActionGroup_nameWithSpaces(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_alert_processing_rule_action_group", "test")
	r := MonitorAlertProcessingRuleActionGroupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.nameWithSpaces(data, "before"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.nameWithSpaces(data, "after"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r MonitorAlertProcessingRuleActionGroupResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := alertprocessingrules.ParseActionRuleID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := monitorclient.From(clients).AlertProcessingRulesClient.GetByName(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving (%s): %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r MonitorAlertProcessingRuleActionGroupResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_alert_processing_rule_action_group" "test" {
  name                 = "acctest-monitor-%d"
  resource_group_name  = azurerm_resource_group.test.name
  add_action_group_ids = [azurerm_monitor_action_group.test.id]
  scopes               = [azurerm_resource_group.test.id]
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorAlertProcessingRuleActionGroupResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_alert_processing_rule_action_group" "import" {
  name                 = azurerm_monitor_alert_processing_rule_action_group.test.name
  resource_group_name  = azurerm_monitor_alert_processing_rule_action_group.test.resource_group_name
  add_action_group_ids = azurerm_monitor_alert_processing_rule_action_group.test.add_action_group_ids
  scopes               = azurerm_monitor_alert_processing_rule_action_group.test.scopes
}
`, r.basic(data))
}

func (r MonitorAlertProcessingRuleActionGroupResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_alert_processing_rule_action_group" "test" {
  name                 = "acctest-monitor-%d"
  resource_group_name  = azurerm_resource_group.test.name
  add_action_group_ids = [azurerm_monitor_action_group.test.id]
  scopes               = [azurerm_resource_group.test.id]
  enabled              = false

  condition {
    signal_type {
      operator = "NotEquals"
      values   = ["Health"]
    }
  }

  schedule {
    recurrence {
      weekly {
        days_of_week = ["Monday"]
      }
    }
  }

  tags = {
    ENV = "Test"
  }
}


`, r.template(data), data.RandomInteger)
}

func (r MonitorAlertProcessingRuleActionGroupResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_alert_processing_rule_action_group" "test" {
  name                 = "acctest-monitor-%d"
  resource_group_name  = azurerm_resource_group.test.name
  description          = "alertprocessingrule-test"
  add_action_group_ids = [azurerm_monitor_action_group.test.id]
  scopes               = [azurerm_resource_group.test.id]
  enabled              = false

  condition {
    alert_context {
      operator = "Contains"
      values   = ["context1", "context2"]
    }

    alert_rule_id {
      operator = "Contains"
      values   = ["ruleId1", "ruleId2"]
    }

    alert_rule_name {
      operator = "DoesNotContain"
      values   = ["ruleName1", "ruleName2"]
    }

    description {
      operator = "DoesNotContain"
      values   = ["description1", "description2"]
    }

    monitor_condition {
      operator = "NotEquals"
      values   = ["Fired"]
    }

    monitor_service {
      operator = "Equals"
      values   = ["Data Box Gateway", "Resource Health", "Prometheus"]
    }

    severity {
      operator = "Equals"
      values   = ["Sev0", "Sev1", "Sev2"]
    }

    signal_type {
      operator = "Equals"
      values   = ["Metric", "Log"]
    }

    target_resource {
      operator = "Contains"
      values   = ["resourceId1", "resourceId2"]
    }

    target_resource_group {
      operator = "DoesNotContain"
      values   = ["rg1", "rg2"]
    }

    target_resource_type {
      operator = "Equals"
      values   = ["Microsoft.Compute/VirtualMachines", "microsoft.batch/batchaccounts"]
    }
  }

  schedule {
    effective_from  = "2022-01-01T01:02:03"
    effective_until = "2022-02-02T01:02:03"
    time_zone       = "Pacific Standard Time"
    recurrence {
      daily {
        start_time = "17:00:00"
        end_time   = "09:00:00"
      }
      weekly {
        days_of_week = ["Sunday", "Saturday"]
      }
      weekly {
        start_time   = "17:00:00"
        end_time     = "18:00:00"
        days_of_week = ["Monday"]
      }
      monthly {
        start_time    = "09:00:00"
        end_time      = "12:00:00"
        days_of_month = [1, 15]
      }
    }
  }

  tags = {
    ENV  = "Test"
    ENV2 = "Test2"
  }
}
`, r.template(data), data.RandomInteger)
}

func (MonitorAlertProcessingRuleActionGroupResource) nameWithSpaces(data acceptance.TestData, description string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-aprag-%[1]d"
  location = "%[2]s"
}

resource "azurerm_monitor_action_group" "test" {
  name                = "acctest-ag-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  short_name          = "acctest-ag"
}

resource "azurerm_monitor_alert_processing_rule_action_group" "test" {
  name                 = "acctest Monitor Rule %[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  add_action_group_ids = [azurerm_monitor_action_group.test.id]
  scopes               = [azurerm_resource_group.test.id]
  description          = "%[3]s"
  enabled              = false
}
`, data.RandomInteger, data.Locations.Primary, description)
}

func (MonitorAlertProcessingRuleActionGroupResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-monitor-maprag-%d"
  location = "%s"
}

resource "azurerm_monitor_action_group" "test" {
  name                = "acctestActionGroup-%d"
  resource_group_name = azurerm_resource_group.test.name
  short_name          = "acctest-ag"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
