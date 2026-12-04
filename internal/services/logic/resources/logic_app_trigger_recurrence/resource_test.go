// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package logic_app_trigger_recurrence_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/logic/2019-05-01/workflows"
	"github.com/hashicorp/go-azure-sdk/resource-manager/logic/2019-05-01/workflowtriggers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	logicclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/logic/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type LogicAppTriggerRecurrenceResource struct{}

func TestAccLogicAppTriggerRecurrence_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Month", 1),
		},
	}, "")
}

func TestAccLogicAppTriggerRecurrence_month(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Month", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Month"),
				check.That(data.ResourceName).Key("interval").HasValue("1"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Month", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Month"),
				check.That(data.ResourceName).Key("interval").HasValue("1"),
			),
		},
		{
			Config:      r.requiresImport(data, "Month", 1),
			ExpectError: acceptance.RequiresImportError("azurerm_logic_app_trigger_recurrence"),
		},
	})
}

func TestAccLogicAppTriggerRecurrence_week(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Week", 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Week"),
				check.That(data.ResourceName).Key("interval").HasValue("2"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_day(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Day", 3),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Day"),
				check.That(data.ResourceName).Key("interval").HasValue("3"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_minute(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Minute", 4),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Minute"),
				check.That(data.ResourceName).Key("interval").HasValue("4"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_second(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Second", 30),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Second"),
				check.That(data.ResourceName).Key("interval").HasValue("30"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_hour(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Hour", 4),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Hour"),
				check.That(data.ResourceName).Key("interval").HasValue("4"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "Month", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Month"),
				check.That(data.ResourceName).Key("interval").HasValue("1"),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data, "Month", 3),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("frequency").HasValue("Month"),
				check.That(data.ResourceName).Key("interval").HasValue("3"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_startTime(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.startTime(data, "2020-01-01T01:02:03Z"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("start_time").HasValue("2020-01-01T01:02:03Z"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_startTimeWithTimeZone(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.startTimeWithTimeZone(data, "2020-01-01T01:02:03Z", "US Eastern Standard Time"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("start_time").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("time_zone").HasValue("US Eastern Standard Time"),
			),
		},
		data.ImportStep(),
		{
			Config: r.startTimeWithTimeZone(data, "2020-01-01T01:02:03Z", "Egypt Standard Time"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("start_time").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("time_zone").HasValue("Egypt Standard Time"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_timeZone(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.timeZone(data, "W. Europe Standard Time"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("time_zone").HasValue("W. Europe Standard Time"),
			),
		},
		data.ImportStep(),
		{
			Config: r.timeZone(data, "US Eastern Standard Time"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("time_zone").HasValue("US Eastern Standard Time"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccLogicAppTriggerRecurrence_schedule(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_logic_app_trigger_recurrence", "test")
	r := LogicAppTriggerRecurrenceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.schedule(data, "Week", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.scheduleUpdated(data, "Week", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data, "Week", 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (LogicAppTriggerRecurrenceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := workflowtriggers.ParseTriggerID(state.ID)
	if err != nil {
		return nil, err
	}

	workflowId := workflows.NewWorkflowID(id.SubscriptionId, id.ResourceGroupName, id.WorkflowName)
	resp, err := logicclient.From(clients).WorkflowClient.Get(ctx, workflowId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", workflowId, err)
	}

	if resp.Model == nil || resp.Model.Properties == nil || resp.Model.Properties.Definition == nil {
		return pointer.To(false), nil
	}

	definition, ok := (*resp.Model.Properties.Definition).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected type for `definition` of %s: %T", workflowId, *resp.Model.Properties.Definition)
	}

	raw, ok := definition["triggers"]
	if !ok || raw == nil {
		return pointer.To(false), nil
	}

	triggers, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected type for `triggers` in definition of %s: %T", workflowId, raw)
	}

	for k := range triggers {
		if strings.EqualFold(k, id.TriggerName) {
			return pointer.To(true), nil
		}
	}

	return pointer.To(false), nil
}

func (LogicAppTriggerRecurrenceResource) basic(data acceptance.TestData, frequency string, interval int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "%s"
  interval     = %d
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, frequency, interval)
}

func (LogicAppTriggerRecurrenceResource) startTime(data acceptance.TestData, startTime string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "Month"
  interval     = 1
  start_time   = "%s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, startTime)
}

func (LogicAppTriggerRecurrenceResource) startTimeWithTimeZone(data acceptance.TestData, startTime string, timeZone string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "Month"
  interval     = 1
  start_time   = "%s"
  time_zone    = "%s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, startTime, timeZone)
}

func (LogicAppTriggerRecurrenceResource) timeZone(data acceptance.TestData, timeZone string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "Month"
  interval     = 1
  time_zone    = "%s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, timeZone)
}

func (r LogicAppTriggerRecurrenceResource) requiresImport(data acceptance.TestData, frequency string, interval int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_logic_app_trigger_recurrence" "import" {
  name         = azurerm_logic_app_trigger_recurrence.test.name
  logic_app_id = azurerm_logic_app_trigger_recurrence.test.logic_app_id
  frequency    = azurerm_logic_app_trigger_recurrence.test.frequency
  interval     = azurerm_logic_app_trigger_recurrence.test.interval
}
`, r.basic(data, frequency, interval))
}

func (LogicAppTriggerRecurrenceResource) schedule(data acceptance.TestData, frequency string, interval int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "%s"
  interval     = %d

  schedule {
    at_these_minutes = [10, 21]
    on_these_days    = ["Monday", "Friday"]
    at_these_hours   = [12, 15]
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, frequency, interval)
}

func (LogicAppTriggerRecurrenceResource) scheduleUpdated(data acceptance.TestData, frequency string, interval int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_logic_app_trigger_recurrence" "test" {
  name         = "frequency-trigger"
  logic_app_id = azurerm_logic_app_workflow.test.id
  frequency    = "%s"
  interval     = %d

  schedule {
    at_these_hours = [10]
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, frequency, interval)
}
