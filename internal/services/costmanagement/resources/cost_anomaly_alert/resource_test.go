// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cost_anomaly_alert_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/costmanagement/2025-03-01/scheduledactionoperationgroup"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	costmanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/costmanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CostAnomalyAlertResource struct{}

func TestAccResourceAnomalyAlert_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_anomaly_alert", "test")
	r := CostAnomalyAlertResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(),
		},
	}, "")
}

func TestAccResourceAnomalyAlert_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_anomaly_alert", "test")
	r := CostAnomalyAlertResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccResourceAnomalyAlert_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_anomaly_alert", "test")
	r := CostAnomalyAlertResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccResourceAnomalyAlert_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_anomaly_alert", "test")
	r := CostAnomalyAlertResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicForImport(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(),
			ExpectError: acceptance.RequiresImportError("azurerm_cost_anomaly_alert"),
		},
	})
}

func TestAccResourceAnomalyAlert_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cost_anomaly_alert", "test")
	r := CostAnomalyAlertResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.update(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update2(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (CostAnomalyAlertResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := scheduledactionoperationgroup.ParseScopedScheduledActionID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := costmanagementclient.From(client).ScheduledActionOperationGroupClient.ScheduledActionsGetByScope(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model.Properties != nil), nil
}

func (CostAnomalyAlertResource) basic() string {
	return `
provider "azurerm" {
  features {}
}

resource "azurerm_cost_anomaly_alert" "test" {
  name            = "acctest-basic"
  display_name    = "Finance budget"
  email_subject   = "Hi"
  email_addresses = ["test@test.com", "test@hashicorp.developer"]
  message         = "Oops, cost anomaly"
}
`
}

func (CostAnomalyAlertResource) basicForImport() string {
	return `
provider "azurerm" {
  features {}
}

resource "azurerm_cost_anomaly_alert" "test" {
  name            = "acctest-import"
  display_name    = "Finance budget"
  email_subject   = "Hi"
  email_addresses = ["test@test.com", "test@hashicorp.developer"]
  message         = "Oops, cost anomaly"
}
`
}

func (CostAnomalyAlertResource) complete() string {
	return `
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_anomaly_alert" "test" {
  name               = "acctest-complete"
  display_name       = "Finance budget"
  subscription_id    = data.azurerm_subscription.test.id
  email_subject      = "Hi"
  email_addresses    = ["test@test.com", "test@hashicorp.developer"]
  notification_email = "othertest@hashicorp.developer"
  message            = "Cost anomaly complete test"
}
`
}

func (r CostAnomalyAlertResource) requiresImport() string {
	return fmt.Sprintf(`
%s

resource "azurerm_cost_anomaly_alert" "import" {
  name            = azurerm_cost_anomaly_alert.test.name
  display_name    = azurerm_cost_anomaly_alert.test.display_name
  email_subject   = azurerm_cost_anomaly_alert.test.email_subject
  email_addresses = azurerm_cost_anomaly_alert.test.email_addresses
  message         = azurerm_cost_anomaly_alert.test.message
}
`, r.basicForImport())
}

func (CostAnomalyAlertResource) update() string {
	return `
provider "azurerm" {
  features {}
}

resource "azurerm_cost_anomaly_alert" "test" {
  name            = "acctest-update"
  display_name    = "Budget"
  email_subject   = "Hi you!"
  email_addresses = ["tester@test.com", "test2@hashicorp.developer"]
  message         = "A cost anomaly for you"
}
`
}

func (CostAnomalyAlertResource) update2() string {
	return `
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_cost_anomaly_alert" "test" {
  name            = "acctest-update"
  display_name    = "Finance budget"
  email_subject   = "Hello you!"
  email_addresses = ["tester@test.com", "test2@hashicorp.developer", "test@test.com"]
  message         = "An updated cost anomaly for you"
  subscription_id = data.azurerm_subscription.test.id
}
`
}
