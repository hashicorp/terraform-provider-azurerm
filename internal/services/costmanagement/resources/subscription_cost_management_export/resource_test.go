// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subscription_cost_management_export_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/costmanagement/2025-03-01/exports"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	costmanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/costmanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SubscriptionCostManagementExportResource struct{}

func TestAccSubscriptionCostManagementExport_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_subscription_cost_management_export", "test")
	r := SubscriptionCostManagementExportResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccSubscriptionCostManagementExport_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_subscription_cost_management_export", "test")
	r := SubscriptionCostManagementExportResource{}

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

func TestAccSubscriptionCostManagementExport_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_subscription_cost_management_export", "test")
	r := SubscriptionCostManagementExportResource{}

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

func TestAccSubscriptionCostManagementExport_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_subscription_cost_management_export", "test")
	r := SubscriptionCostManagementExportResource{}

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
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSubscriptionCostManagementExport_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_subscription_cost_management_export", "test")
	r := SubscriptionCostManagementExportResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_subscription_cost_management_export"),
		},
	})
}

func (t SubscriptionCostManagementExportResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := exports.ParseScopedExportID(state.ID)
	if err != nil {
		return nil, err
	}

	var opts exports.GetOperationOptions
	resp, err := costmanagementclient.From(clients).ExportClient.Get(ctx, *id, opts)
	if err != nil {
		return nil, fmt.Errorf("retrieving (%s): %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (SubscriptionCostManagementExportResource) basic(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	end := time.Now().AddDate(0, 0, 2).Format("2006-01-02")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cm-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "unlikely23exst2acct%s"
  resource_group_name = azurerm_resource_group.test.name

  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "test" {
  name               = "acctestcontainer%s"
  storage_account_id = azurerm_storage_account.test.id
}

resource "azurerm_subscription_cost_management_export" "test" {
  name                         = "accrg%d"
  subscription_id              = data.azurerm_subscription.test.id
  recurrence_type              = "Monthly"
  recurrence_period_start_date = "%sT00:00:00Z"
  recurrence_period_end_date   = "%sT00:00:00Z"

  partition_data = true

  export_data_storage_location {
    container_id     = "${azurerm_storage_account.test.id}/blobServices/default/containers/${azurerm_storage_container.test.name}"
    root_folder_path = "root"
  }

  export_data_options {
    type       = "Usage"
    time_frame = "TheLastMonth"
  }
}
	`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString, data.RandomInteger, start, end)
}

func (SubscriptionCostManagementExportResource) complete(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	end := time.Now().AddDate(0, 0, 2).Format("2006-01-02")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cm-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "unlikely23exst2acct%s"
  resource_group_name = azurerm_resource_group.test.name

  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "test" {
  name                 = "acctestcontainer%s"
  storage_account_name = azurerm_storage_account.test.name
}

resource "azurerm_subscription_cost_management_export" "test" {
  name                         = "accrg%d"
  subscription_id              = data.azurerm_subscription.test.id
  location                     = azurerm_resource_group.test.location
  recurrence_type              = "Daily"
  recurrence_period_start_date = "%sT00:00:00Z"
  recurrence_period_end_date   = "%sT00:00:00Z"
  description                  = "This is a test export"

  file_format      = "Parquet"
  compression_mode = "snappy"
  partition_data   = true

  identity {
    type = "SystemAssigned"
  }

  export_data_storage_location {
    container_id     = "${azurerm_storage_account.test.id}/blobServices/default/containers/${azurerm_storage_container.test.name}"
    root_folder_path = "root"
  }

  export_data_options {
    type       = "Usage"
    time_frame = "MonthToDate"

    data_version     = "2019-11-01"
    data_granularity = "Daily"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString, data.RandomInteger, start, end)
}

func (SubscriptionCostManagementExportResource) update(data acceptance.TestData) string {
	start := time.Now().AddDate(0, 3, 0).Format("2006-01-02")
	end := time.Now().AddDate(0, 4, 0).Format("2006-01-02")

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_subscription" "test" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cm-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "unlikely23exst2acct%s"
  resource_group_name = azurerm_resource_group.test.name

  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "test" {
  name               = "acctestcontainer%s"
  storage_account_id = azurerm_storage_account.test.id
}

resource "azurerm_subscription_cost_management_export" "test" {
  name                         = "accrg%d"
  subscription_id              = data.azurerm_subscription.test.id
  recurrence_type              = "Weekly"
  recurrence_period_start_date = "%sT00:00:00Z"
  recurrence_period_end_date   = "%sT00:00:00Z"

  partition_data = true

  export_data_storage_location {
    container_id     = "${azurerm_storage_account.test.id}/blobServices/default/containers/${azurerm_storage_container.test.name}"
    root_folder_path = "root"
  }

  export_data_options {
    type       = "Usage"
    time_frame = "MonthToDate"
  }
}
	`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString, data.RandomInteger, start, end)
}

func (SubscriptionCostManagementExportResource) requiresImport(data acceptance.TestData) string {
	template := SubscriptionCostManagementExportResource{}.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_subscription_cost_management_export" "import" {
  name                         = azurerm_subscription_cost_management_export.test.name
  subscription_id              = azurerm_subscription_cost_management_export.test.subscription_id
  recurrence_type              = azurerm_subscription_cost_management_export.test.recurrence_type
  recurrence_period_start_date = azurerm_subscription_cost_management_export.test.recurrence_period_start_date
  recurrence_period_end_date   = azurerm_subscription_cost_management_export.test.recurrence_period_start_date

  partition_data = true

  export_data_storage_location {
    container_id     = "${azurerm_storage_account.test.id}/blobServices/default/containers/${azurerm_storage_container.test.name}"
    root_folder_path = "root"
  }

  export_data_options {
    type       = "Usage"
    time_frame = "TheLastMonth"
  }
}
`, template)
}
