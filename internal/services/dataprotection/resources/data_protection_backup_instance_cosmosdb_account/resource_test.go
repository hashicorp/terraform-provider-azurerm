// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_instance_cosmosdb_account_test

import (
	"context"
	"fmt"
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

type DataProtectionBackupInstanceCosmosdbAccountResource struct{}

func TestAccDataProtectionBackupInstanceCosmosdbAccount_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_cosmosdb_account", "test")
	r := DataProtectionBackupInstanceCosmosdbAccountResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccDataProtectionBackupInstanceCosmosdbAccount_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_cosmosdb_account", "test")
	r := DataProtectionBackupInstanceCosmosdbAccountResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("protection_state").HasValue("ProtectionConfigured"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccDataProtectionBackupInstanceCosmosdbAccount_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_cosmosdb_account", "test")
	r := DataProtectionBackupInstanceCosmosdbAccountResource{}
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

func TestAccDataProtectionBackupInstanceCosmosdbAccount_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_protection_backup_instance_cosmosdb_account", "test")
	r := DataProtectionBackupInstanceCosmosdbAccountResource{}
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
	})
}

func (r DataProtectionBackupInstanceCosmosdbAccountResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := backupinstanceresources.ParseBackupInstanceID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := dataprotectionclient.From(client).BackupInstanceClient20260601.BackupInstancesGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r DataProtectionBackupInstanceCosmosdbAccountResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-dp-cosmos-%[1]d"
  location = "%[2]s"
}

resource "azurerm_data_protection_backup_vault" "test" {
  name                = "acctest-dbv-cosmos-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  datastore_type      = "VaultStore"
  redundancy          = "LocallyRedundant"
  soft_delete         = "Off"

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_data_protection_backup_policy_cosmosdb_account" "test" {
  name                            = "acctest-dbp-cosmos-%[1]d"
  data_protection_backup_vault_id = azurerm_data_protection_backup_vault.test.id
  backup_schedule                 = "R/2026-02-08T10:00:00+00:00/P1W"
  default_retention_duration      = "P10Y"
}

resource "azurerm_cosmosdb_account" "test" {
  name                = "acctestcosmos%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  offer_type          = "Standard"
  kind                = "GlobalDocumentDB"

  consistency_policy {
    consistency_level = "Session"
  }

  backup {
    type = "Continuous"
    tier = "Continuous7Days"
  }

  geo_location {
    location          = azurerm_resource_group.test.location
    failover_priority = 0
  }
}

resource "azurerm_data_protection_backup_policy_cosmosdb_account" "another" {
  name                            = "acctest-dbp-cosmos-other-%[1]d"
  data_protection_backup_vault_id = azurerm_data_protection_backup_vault.test.id
  backup_schedule                 = "R/2026-02-09T10:00:00+00:00/P1W"
  default_retention_duration      = "P5Y"
}

resource "azurerm_role_assignment" "reader" {
  scope                = azurerm_resource_group.test.id
  role_definition_name = "Reader"
  principal_id         = azurerm_data_protection_backup_vault.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "cosmos_operator" {
  scope                = azurerm_cosmosdb_account.test.id
  role_definition_name = "Cosmos DB Operator"
  principal_id         = azurerm_data_protection_backup_vault.test.identity[0].principal_id
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r DataProtectionBackupInstanceCosmosdbAccountResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_instance_cosmosdb_account" "test" {
  name                                              = "acctest-dbi-cosmos-%d"
  location                                          = azurerm_resource_group.test.location
  data_protection_backup_vault_id                   = azurerm_data_protection_backup_vault.test.id
  data_protection_backup_policy_cosmosdb_account_id = azurerm_data_protection_backup_policy_cosmosdb_account.test.id
  cosmosdb_account_id                               = azurerm_cosmosdb_account.test.id

  depends_on = [
    azurerm_role_assignment.reader,
    azurerm_role_assignment.cosmos_operator,
  ]
}
`, r.template(data), data.RandomInteger)
}

func (r DataProtectionBackupInstanceCosmosdbAccountResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_instance_cosmosdb_account" "import" {
  name                                              = azurerm_data_protection_backup_instance_cosmosdb_account.test.name
  location                                          = azurerm_data_protection_backup_instance_cosmosdb_account.test.location
  data_protection_backup_vault_id                   = azurerm_data_protection_backup_instance_cosmosdb_account.test.data_protection_backup_vault_id
  data_protection_backup_policy_cosmosdb_account_id = azurerm_data_protection_backup_instance_cosmosdb_account.test.data_protection_backup_policy_cosmosdb_account_id
  cosmosdb_account_id                               = azurerm_data_protection_backup_instance_cosmosdb_account.test.cosmosdb_account_id
}
`, r.basic(data))
}

func (r DataProtectionBackupInstanceCosmosdbAccountResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_protection_backup_instance_cosmosdb_account" "test" {
  name                                              = "acctest-dbi-cosmos-%d"
  location                                          = azurerm_resource_group.test.location
  data_protection_backup_vault_id                   = azurerm_data_protection_backup_vault.test.id
  data_protection_backup_policy_cosmosdb_account_id = azurerm_data_protection_backup_policy_cosmosdb_account.another.id
  cosmosdb_account_id                               = azurerm_cosmosdb_account.test.id

  depends_on = [
    azurerm_role_assignment.reader,
    azurerm_role_assignment.cosmos_operator,
  ]
}
`, r.template(data), data.RandomInteger)
}
