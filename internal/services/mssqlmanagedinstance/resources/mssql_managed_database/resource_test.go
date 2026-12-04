// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
)

type MssqlManagedDatabaseResource struct{}

func TestAccMsSqlManagedDatabase_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
	})
}

func TestAccMsSqlManagedDatabase_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
	})
}

func TestAccMsSqlManagedDatabase_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
	})
}

func TestAccMsSqlManagedDatabase_withRetentionPolicies(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withRetentionPolicies(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withRetentionPoliciesUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMsSqlManagedDatabase_shortTermRetentionImmutability(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.shortTermRetentionImmutability(data, false, 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.shortTermRetentionImmutability(data, true, 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.shortTermRetentionImmutability(data, true, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMsSqlManagedDatabase_shortTermRetentionImmutabilityLocked(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.shortTermRetentionImmutability(data, true, 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMsSqlManagedDatabase_withPartialRetentionPolicies(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "test")
	r := MssqlManagedDatabaseResource{}

	weekly := `weekly_retention = "P10D"`
	monthly := `monthly_retention = "P10D"`
	yearly := `yearly_retention = "P2Y"`
	yearlyWithWeekOfYear := `yearly_retention = "P3Y"` + "\nweek_of_year = 42"

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withPartialRetentionPolicies(data, weekly),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withPartialRetentionPolicies(data, monthly),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withPartialRetentionPolicies(data, yearly),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withPartialRetentionPolicies(data, yearlyWithWeekOfYear),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withPartialRetentionPolicies(data, weekly),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMsSqlManagedDatabase_pointInTimeRestore(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "pitr")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - sets up what the resource needs, before the resource itself
			Config: r.basic(data), // Sets up for pitr
		},
		{
			PreConfig: func() { time.Sleep(11 * time.Minute) },
			Config:    r.pointInTimeRestore(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
	})
}

func TestAccMsSqlManagedDatabase_recoverDatabase(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database", "recovery")
	r := MssqlManagedDatabaseResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - sets up what the resource needs, before the resource itself
			Config: r.basic(data),
		},
		{
			Config: r.recovery(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(""),
	})
}

func (r MssqlManagedDatabaseResource) Exists(ctx context.Context, client sdk.ClientProvider, state *acceptance.InstanceState) (*bool, error) {
	id, err := commonids.ParseManagedInstanceDatabaseID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := mssqlmanagedinstanceclient.From(client).ManagedDatabasesClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving SQL Managed Database %q: %+v", id.ID(), err)
	}

	return pointer.To(true), nil
}

func (r MssqlManagedDatabaseResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d"
}
`, MsSqlManagedInstanceResource{}.basic(data), data.RandomInteger)
}

func (r MssqlManagedDatabaseResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d"
  tags                = { Environment = "Testing" }
}
`, MsSqlManagedInstanceResource{}.basic(data), data.RandomInteger)
}

func (r MssqlManagedDatabaseResource) withRetentionPolicies(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d"

  long_term_retention_policy {
    weekly_retention  = "P1W"
    monthly_retention = "P1M"
    yearly_retention  = "P1Y"
    week_of_year      = 1
  }

  short_term_retention_days = 3

}
`, MsSqlManagedInstanceResource{}.basic(data), data.RandomInteger)
}

func (r MssqlManagedDatabaseResource) withRetentionPoliciesUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d"

  long_term_retention_policy {
    weekly_retention  = "P10D"
    monthly_retention = "P1M"
    yearly_retention  = "P1Y"
    week_of_year      = 4
  }

  short_term_retention_days = 4

}
`, MsSqlManagedInstanceResource{}.basic(data), data.RandomInteger)
}

func (r MssqlManagedDatabaseResource) shortTermRetentionImmutability(data acceptance.TestData, locked bool, retentionDays int) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  name                                     = "acctest-%[2]d"
  managed_instance_id                      = azurerm_mssql_managed_instance.test.id
  short_term_retention_days                = %[4]d
  short_term_retention_immutability_locked = %[3]t
}
`, MsSqlManagedInstanceResource{}.basicWithDatabaseFormat(data, "AlwaysUpToDate"), data.RandomInteger, locked, retentionDays)
}

func (r MssqlManagedDatabaseResource) withPartialRetentionPolicies(data acceptance.TestData, retention string) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "test" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d"

  long_term_retention_policy {
    %[3]s
  }
}
`, MsSqlManagedInstanceResource{}.basic(data), data.RandomInteger, retention)
}

func (r MssqlManagedDatabaseResource) pointInTimeRestore(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

# Valid point in time range from 7 days early to now and not before source server creation time
resource "time_static" "pitr" {
  depends_on = [azurerm_mssql_managed_database.test]
}

resource "time_offset" "pitr" {
  base_rfc3339   = time_static.pitr.rfc3339
  offset_minutes = -1
}

resource "azurerm_mssql_managed_database" "pitr" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d-pitr"

  point_in_time_restore {
    restore_point_in_time = time_offset.pitr.rfc3339
    source_database_id    = azurerm_mssql_managed_database.test.id
  }
}
`, MssqlManagedDatabaseResource{}.basic(data), data.RandomInteger)
}

func (r MssqlManagedDatabaseResource) recovery(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_database" "recovery" {
  managed_instance_id = azurerm_mssql_managed_instance.test.id
  name                = "acctest-%[2]d-rec"
  recover_database_id = "${azurerm_mssql_managed_database.test.managed_instance_id}/recoverableDatabases/${azurerm_mssql_managed_database.test.name}"
}
`, MssqlManagedDatabaseResource{}.basic(data), data.RandomInteger)
}
