// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_policy_blob_storage_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/basebackuppolicyresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataProtectionBackupPolicyBlobStorageResource struct{}

func TestAccDataProtectionBackupPolicyBlobStorage_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_policy_blob_storage", "test")
	r := DataProtectionBackupPolicyBlobStorageResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccDataProtectionBackupPolicyBlobStorage_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_policy_blob_storage", "test")
	r := DataProtectionBackupPolicyBlobStorageResource{}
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

func TestAccDataProtectionBackupPolicyBlobStorage_vaultbackup(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_policy_blob_storage", "test")
	r := DataProtectionBackupPolicyBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.vaultBackup(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDataProtectionBackupPolicyBlobStorage_hybrid(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_policy_blob_storage", "test")
	r := DataProtectionBackupPolicyBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.hybrid(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("operational_default_retention_duration").HasValue("P30D"),
				check.That(data.ResourceName).Key("vault_default_retention_duration").HasValue("P90D"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDataProtectionBackupPolicyBlobStorage_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_policy_blob_storage", "test")
	r := DataProtectionBackupPolicyBlobStorageResource{}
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

func (r DataProtectionBackupPolicyBlobStorageResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := basebackuppolicyresources.ParseBackupPolicyID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := dataprotectionclient.From(client).BackupPolicyClient.BackupPoliciesGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving DataProtection BackupPolicy (%q): %+v", id, err)
	}
	return pointer.To(true), nil
}

func (r DataProtectionBackupPolicyBlobStorageResource) template(data acceptance.TestData) string {
	template := fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-dataprotection-%d"
  location = "%s"
}
`, data.RandomInteger, data.Locations.Primary)
	if !features.SixPointOh() {
		return fmt.Sprintf(`
%[1]s

resource "azurerm_data_protection_backup_vault" "test" {
  name                = "acctest-bv-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  datastore_type      = "VaultStore"
  redundancy          = "LocallyRedundant"
}
`, template, data.RandomInteger)
	}

	return fmt.Sprintf(`
%[1]s

resource "azurerm_data_protection_backup_vault" "test" {
  name                = "acctest-bv-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  storage_setting {
    datastore_type = "VaultStore"
    redundancy     = "LocallyRedundant"
  }
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupPolicyBlobStorageResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_policy_blob_storage" "test" {
  name                                   = "acctest-dbp-%d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupPolicyBlobStorageResource) vaultBackup(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_policy_blob_storage" "test" {
  name                                   = "acctest-dbp-%d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"
  vault_default_retention_duration       = "P7D"
  backup_repeating_time_intervals        = ["R/2024-05-08T11:30:00+00:00/P1W"]

  retention_rule {
    name     = "Monthly"
    priority = 15
    life_cycle {
      duration        = "P6M"
      data_store_type = "VaultStore"
    }
    criteria {
      days_of_month = [1, 2, 0]
    }
  }

  retention_rule {
    name     = "Daily"
    priority = 25
    life_cycle {
      duration        = "P7D"
      data_store_type = "VaultStore"
    }
    criteria {
      days_of_week           = ["Thursday"]
      months_of_year         = ["November"]
      weeks_of_month         = ["First"]
      scheduled_backup_times = ["2024-05-08T02:30:00Z"]
    }
  }
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupPolicyBlobStorageResource) hybrid(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_policy_blob_storage" "test" {
  name                                   = "acctest-dbp-%d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"
  vault_default_retention_duration       = "P90D"
  backup_repeating_time_intervals        = ["R/2026-01-01T02:00:00+11:00/P1D"]
  time_zone                              = "AUS Eastern Standard Time"
}
`, r.template(data), data.RandomInteger)
}

func (r DataProtectionBackupPolicyBlobStorageResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_policy_blob_storage" "import" {
  name                                   = azurerm_data_protection_backup_policy_blob_storage.test.name
  vault_id                               = azurerm_data_protection_backup_policy_blob_storage.test.vault_id
  operational_default_retention_duration = "P30D"
}
`, config)
}
