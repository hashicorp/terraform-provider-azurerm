// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cost_management_scheduled_action_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/costmanagement/2025-03-01/scheduledactionoperationgroup"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	costmanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/costmanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CostManagementScheduledActionResource struct{}

func TestAccCostManagementScheduledAction_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.daily(data),
		},
	}, "")
}

func TestAccCostManagementScheduledAction_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.daily(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCostManagementScheduledAction_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.daily(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.monthDay(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.weekly(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.monthWeekDay(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCostManagementScheduledAction_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.daily(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_cost_management_scheduled_action"),
		},
	})
}

func TestAccCostManagementScheduledAction_emailAddressSender(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.emailAddressSender(data, "test@test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.emailAddressSender(data, "test2@test2.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCostManagementScheduledAction_noEmailAddressSenderServicePrincipal(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.noEmailAddressSender(data, false),
			ExpectError: regexp.MustCompile("`email_address_sender` is required when authenticated as a service principal"),
		},
	})
}

func TestAccCostManagementScheduledAction_noEmailAddressSenderUserPrincipal(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_management_scheduled_action", "test")
	r := CostManagementScheduledActionResource{}

	if _, ok := os.LookupEnv("ARM_TEST_AS_USER"); !ok {
		t.Skip("`ARM_TEST_AS_USER` is not specified")
	}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.noEmailAddressSender(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (t CostManagementScheduledActionResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := scheduledactionoperationgroup.ParseScopedScheduledActionID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := costmanagementclient.From(clients).ScheduledActionOperationGroupClient.ScheduledActionsGetByScope(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving (%s): %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (CostManagementScheduledActionResource) daily(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:DailyCosts"

  display_name         = "CostByServiceView%s"
  email_subject        = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses      = ["test@test.com", "hashicorp@test.com"]
  email_address_sender = "test@test.com"

  frequency  = "Daily"
  start_date = "%s"
  end_date   = "%s"
}
`, data.RandomString, data.RandomString, start, end)
}

func (CostManagementScheduledActionResource) monthWeekDay(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:DailyCosts"

  display_name         = "CostByService%s"
  message              = "Hi"
  email_subject        = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses      = ["test@test.com", "hashicorp@test.com"]
  email_address_sender = "test@test.com"

  days_of_week   = ["Monday"]
  weeks_of_month = ["First"]
  frequency      = "Monthly"
  start_date     = "%s"
  end_date       = "%s"
}
`, data.RandomString, data.RandomString, start, end)
}

func (CostManagementScheduledActionResource) monthDay(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:DailyCosts"

  display_name         = "CostByService%s"
  message              = "Hi"
  email_subject        = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses      = ["test@test.com", "hashicorp@test.com"]
  email_address_sender = "test@test.com"

  hour_of_day  = 23
  day_of_month = 30
  frequency    = "Monthly"
  start_date   = "%s"
  end_date     = "%s"
}
`, data.RandomString, data.RandomString, start, end)
}

func (CostManagementScheduledActionResource) weekly(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:DailyCosts"

  display_name         = "CostByService%s"
  message              = "Hi"
  email_subject        = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses      = ["test@test.com", "hashicorp@test.com"]
  email_address_sender = "test@test.com"

  days_of_week = ["Friday"]
  hour_of_day  = 0
  frequency    = "Weekly"
  start_date   = "%s"
  end_date     = "%s"
}
`, data.RandomString, data.RandomString, start, end)
}

func (CostManagementScheduledActionResource) requiresImport(data acceptance.TestData) string {
	template := CostManagementScheduledActionResource{}.daily(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cost_management_scheduled_action" "import" {
  name = azurerm_cost_management_scheduled_action.test.name

  view_id = azurerm_cost_management_scheduled_action.test.view_id

  display_name         = azurerm_cost_management_scheduled_action.test.display_name
  email_subject        = azurerm_cost_management_scheduled_action.test.email_subject
  email_addresses      = azurerm_cost_management_scheduled_action.test.email_addresses
  email_address_sender = azurerm_cost_management_scheduled_action.test.email_address_sender

  frequency  = azurerm_cost_management_scheduled_action.test.frequency
  start_date = azurerm_cost_management_scheduled_action.test.start_date
  end_date   = azurerm_cost_management_scheduled_action.test.end_date
}
`, template)
}

func (CostManagementScheduledActionResource) emailAddressSender(data acceptance.TestData, emailAddressSender string) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:CostByService"

  display_name         = "CostByServiceView%s"
  email_subject        = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses      = ["test@test.com", "hashicorp@test.com"]
  email_address_sender = "%s"

  frequency  = "Daily"
  start_date = "%s"
  end_date   = "%s"
}
`, data.RandomString, data.RandomString, emailAddressSender, start, end)
}

func (CostManagementScheduledActionResource) noEmailAddressSender(data acceptance.TestData, userPrincipal bool) string {
	start := time.Now().AddDate(0, 0, 1).UTC().Format("2006-01-02T00:00:00Z")
	end := time.Now().AddDate(0, 0, 2).UTC().Format("2006-01-02T00:00:00Z")

	providerConfig := `
provider "azurerm" {
  features {}
}
`
	if userPrincipal {
		providerConfig = `
provider "azurerm" {
  client_id               = ""
  client_certificate_path = ""
  client_secret           = ""
  features {}
}
`
	}

	return fmt.Sprintf(`
%s

data "azurerm_subscription" "test" {}

resource "azurerm_cost_management_scheduled_action" "test" {
  name = "testcostview%s"

  view_id = "${data.azurerm_subscription.test.id}/providers/Microsoft.CostManagement/views/ms:CostByService"

  display_name    = "CostByServiceView%s"
  email_subject   = substr("Cost Management Report for ${data.azurerm_subscription.test.display_name} Subscription", 0, 50)
  email_addresses = ["test@test.com", "hashicorp@test.com"]

  frequency  = "Daily"
  start_date = "%s"
  end_date   = "%s"
}
`, providerConfig, data.RandomString, data.RandomString, start, end)
}
