// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_instance_blob_storage_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2026-06-01/backupinstanceresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataProtectionBackupInstanceBlobStorageResource struct{}

func TestAccDataProtectionBackupInstanceBlobStorage_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccDataProtectionBackupInstanceBlobStorage_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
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

func TestAccDataProtectionBackupInstanceBlobStorage_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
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

func TestAccDataProtectionBackupInstanceBlobStorage_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.completeUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDataProtectionBackupInstanceBlobStorage_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basicUpdate(data),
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

// Enabling auto protection is irreversible in Azure: a Backup Instance cannot be switched back to a container list,
// so none of the auto protection tests attempt to do so - the guard against it is only verified with a plan-only step.
func TestAccDataProtectionBackupInstanceBlobStorage_autoProtection(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.autoProtection(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("auto_protection_enabled").HasValue("true"),
				check.That(data.ResourceName).Key("excluded_container_name_prefixes.#").HasValue("0"),
			),
		},
		data.ImportStep(),
		{
			Config: r.autoProtectionExcludedPrefixes(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("excluded_container_name_prefixes.#").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.autoProtection(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("excluded_container_name_prefixes.#").HasValue("0"),
			),
		},
		data.ImportStep(),
		{
			// switching back to a container list must be rejected at plan time
			Config:      r.complete(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`auto_protection_enabled` cannot be changed from `true` to `false`"),
		},
		{
			// as must removing the container selection altogether
			Config:      r.basicVaulted(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`auto_protection_enabled` cannot be changed from `true` to `false`"),
		},
	})
}

func TestAccDataProtectionBackupInstanceBlobStorage_autoProtectionFromContainerNames(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("auto_protection_enabled").HasValue("false"),
			),
		},
		data.ImportStep(),
		{
			// migrating from a container list to auto protection is an in-place update (ResourceTest asserts no replacement)
			Config: r.autoProtectionExcludedPrefixes(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("auto_protection_enabled").HasValue("true"),
				check.That(data.ResourceName).Key("storage_account_container_names.#").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDataProtectionBackupInstanceBlobStorage_autoProtectionInvalidConfig(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_blob_storage", "test")
	r := DataProtectionBackupInstanceBlobStorageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.autoProtectionWithContainerNames(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`storage_account_container_names` cannot be set when `auto_protection_enabled` is `true`"),
		},
		{
			Config:      r.excludedPrefixesWithoutAutoProtection(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`excluded_container_name_prefixes` can only be set when `auto_protection_enabled` is `true`"),
		},
	})
}

func (r DataProtectionBackupInstanceBlobStorageResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := backupinstanceresources.ParseBackupInstanceID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := dataprotectionclient.From(client).BackupInstanceClient20260601.BackupInstancesGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(true), nil
}

func (r DataProtectionBackupInstanceBlobStorageResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-dataprotection-%[1]d"
  location = "%[2]s"
}

resource "azurerm_storage_account" "test" {
  name                            = "acctestsa%[3]d"
  resource_group_name             = azurerm_resource_group.test.name
  location                        = azurerm_resource_group.test.location
  account_tier                    = "Standard"
  account_replication_type        = "LRS"
  allow_nested_items_to_be_public = true
}

resource "azurerm_storage_container" "test" {
  name                  = "testaccsc%[3]d"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "blob"
}

resource "azurerm_storage_container" "another" {
  name                  = "testaccsc2%[3]d"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "blob"
}

resource "azurerm_data_protection_backup_vault" "test" {
  name                = "acctest-dataprotection-vault-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  datastore_type      = "VaultStore"
  redundancy          = "LocallyRedundant"
  soft_delete         = "Off"
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "test" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Account Backup Contributor"
  principal_id         = azurerm_data_protection_backup_vault.test.identity[0].principal_id
}

resource "azurerm_data_protection_backup_policy_blob_storage" "test" {
  name                                   = "acctest-dbp-%[1]d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"
}

resource "azurerm_data_protection_backup_policy_blob_storage" "another" {
  name                                   = "acctest-dbp-other-%[1]d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"
}

resource "azurerm_data_protection_backup_policy_blob_storage" "hybrid" {
  name                                   = "acctest-dbp-hybrid-%[1]d"
  vault_id                               = azurerm_data_protection_backup_vault.test.id
  operational_default_retention_duration = "P30D"

  backup_repeating_time_intervals  = ["R/2024-05-08T11:30:00+00:00/P1W"]
  vault_default_retention_duration = "P7D"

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
}
	`, data.RandomInteger, data.Locations.Primary, data.RandomIntOfLength(8))
}

func (r DataProtectionBackupInstanceBlobStorageResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name               = "acctest-dbi-%d"
  location           = azurerm_resource_group.test.location
  vault_id           = azurerm_data_protection_backup_vault.test.id
  storage_account_id = azurerm_storage_account.test.id
  backup_policy_id   = azurerm_data_protection_backup_policy_blob_storage.test.id

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) basicUpdate(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name               = "acctest-dbi-%d"
  location           = azurerm_resource_group.test.location
  vault_id           = azurerm_data_protection_backup_vault.test.id
  storage_account_id = azurerm_storage_account.test.id
  backup_policy_id   = azurerm_data_protection_backup_policy_blob_storage.another.id

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "import" {
  name               = azurerm_data_protection_backup_instance_blob_storage.test.name
  location           = azurerm_data_protection_backup_instance_blob_storage.test.location
  vault_id           = azurerm_data_protection_backup_instance_blob_storage.test.vault_id
  storage_account_id = azurerm_data_protection_backup_instance_blob_storage.test.storage_account_id
  backup_policy_id   = azurerm_data_protection_backup_instance_blob_storage.test.backup_policy_id

  depends_on = [azurerm_role_assignment.test]
}
`, config)
}

func (r DataProtectionBackupInstanceBlobStorageResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                            = "acctest-dbi-%d"
  location                        = azurerm_resource_group.test.location
  vault_id                        = azurerm_data_protection_backup_vault.test.id
  storage_account_id              = azurerm_storage_account.test.id
  backup_policy_id                = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  storage_account_container_names = [azurerm_storage_container.test.name]

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) completeUpdate(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                            = "acctest-dbi-%d"
  location                        = azurerm_resource_group.test.location
  vault_id                        = azurerm_data_protection_backup_vault.test.id
  storage_account_id              = azurerm_storage_account.test.id
  backup_policy_id                = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  storage_account_container_names = [azurerm_storage_container.another.name]

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) basicVaulted(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name               = "acctest-dbi-%d"
  location           = azurerm_resource_group.test.location
  vault_id           = azurerm_data_protection_backup_vault.test.id
  storage_account_id = azurerm_storage_account.test.id
  backup_policy_id   = azurerm_data_protection_backup_policy_blob_storage.hybrid.id

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) autoProtection(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                    = "acctest-dbi-%d"
  location                = azurerm_resource_group.test.location
  vault_id                = azurerm_data_protection_backup_vault.test.id
  storage_account_id      = azurerm_storage_account.test.id
  backup_policy_id        = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  auto_protection_enabled = true

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) autoProtectionExcludedPrefixes(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                             = "acctest-dbi-%d"
  location                         = azurerm_resource_group.test.location
  vault_id                         = azurerm_data_protection_backup_vault.test.id
  storage_account_id               = azurerm_storage_account.test.id
  backup_policy_id                 = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  auto_protection_enabled          = true
  excluded_container_name_prefixes = ["temp-", azurerm_storage_container.another.name]

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) autoProtectionWithContainerNames(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                            = "acctest-dbi-%d"
  location                        = azurerm_resource_group.test.location
  vault_id                        = azurerm_data_protection_backup_vault.test.id
  storage_account_id              = azurerm_storage_account.test.id
  backup_policy_id                = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  auto_protection_enabled         = true
  storage_account_container_names = [azurerm_storage_container.test.name]

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}

func (r DataProtectionBackupInstanceBlobStorageResource) excludedPrefixesWithoutAutoProtection(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
resource "azurerm_data_protection_backup_instance_blob_storage" "test" {
  name                             = "acctest-dbi-%d"
  location                         = azurerm_resource_group.test.location
  vault_id                         = azurerm_data_protection_backup_vault.test.id
  storage_account_id               = azurerm_storage_account.test.id
  backup_policy_id                 = azurerm_data_protection_backup_policy_blob_storage.hybrid.id
  auto_protection_enabled          = false
  excluded_container_name_prefixes = ["temp-"]

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_storage_container.test,
    azurerm_storage_container.another,
  ]
}
`, template, data.RandomInteger)
}
