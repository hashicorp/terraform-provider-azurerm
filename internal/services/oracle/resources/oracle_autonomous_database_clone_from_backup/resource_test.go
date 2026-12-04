// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_autonomous_database_clone_from_backup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type OracleAutonomousDatabaseCloneFromBackupResource struct{}

func TestAccAutonomousDatabaseCloneFromBackup_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_oracle_autonomous_database_clone_from_backup", "test")
	r := AutonomousDatabaseCloneFromBackupResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccAutonomousDatabaseCloneFromBackup_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_oracle_autonomous_database_clone_from_backup", "test")
	r := OracleAutonomousDatabaseCloneFromBackupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password", "backup_timestamp"),
	})
}

func TestAccAutonomousDatabaseCloneFromBackup_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_oracle_autonomous_database_clone_from_backup", "test")
	r := OracleAutonomousDatabaseCloneFromBackupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccAutonomousDatabaseCloneFromBackup_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_oracle_autonomous_database_clone_from_backup", "test")
	r := OracleAutonomousDatabaseCloneFromBackupResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password", "backup_timestamp"),
	})
}

func (r OracleAutonomousDatabaseCloneFromBackupResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := autonomousdatabases.ParseAutonomousDatabaseID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := oracleclient.From(clients).OracleClient.AutonomousDatabases.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r OracleAutonomousDatabaseCloneFromBackupResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`


provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database_clone_from_backup" "test" {
  name                = "ADB%[1]dclone"
  resource_group_name = "19CTest"
  location            = "eastus"

  source_autonomous_database_id = "/subscriptions/049e5678-fbb1-4861-93f3-7528bd0779fd/resourceGroups/19CTest/providers/Oracle.Database/autonomousDatabases/adbsTestPublicClone"
  clone_type                    = "Full"
  backup_timestamp              = "2025-09-23T02:22:13.000Z"

  admin_password                   = "BEstrO0ng_#11"
  backup_retention_period_in_days  = 7
  character_set                    = "AL32UTF8"
  compute_count                    = 2.0
  compute_model                    = "ECPU"
  data_storage_size_in_tb          = 1
  database_version                 = "19c"
  database_workload                = "OLTP"
  display_name                     = "ADB%[1]dclone"
  license_model                    = "LicenseIncluded"
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = true
  mtls_connection_required         = true
  national_character_set           = "AL16UTF16"
  allowed_ip_addresses             = []

}
`, data.RandomInteger)
}

func (r OracleAutonomousDatabaseCloneFromBackupResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_oracle_autonomous_database_clone_from_backup" "import" {
  name                             = azurerm_oracle_autonomous_database_clone_from_backup.test.name
  resource_group_name              = azurerm_oracle_autonomous_database_clone_from_backup.test.resource_group_name
  location                         = azurerm_oracle_autonomous_database_clone_from_backup.test.location
  source_autonomous_database_id    = azurerm_oracle_autonomous_database_clone_from_backup.test.source_autonomous_database_id
  clone_type                       = azurerm_oracle_autonomous_database_clone_from_backup.test.clone_type
  admin_password                   = azurerm_oracle_autonomous_database_clone_from_backup.test.admin_password
  backup_retention_period_in_days  = azurerm_oracle_autonomous_database_clone_from_backup.test.backup_retention_period_in_days
  character_set                    = azurerm_oracle_autonomous_database_clone_from_backup.test.character_set
  compute_count                    = azurerm_oracle_autonomous_database_clone_from_backup.test.compute_count
  compute_model                    = azurerm_oracle_autonomous_database_clone_from_backup.test.compute_model
  data_storage_size_in_tb          = azurerm_oracle_autonomous_database_clone_from_backup.test.data_storage_size_in_tb
  database_version                 = azurerm_oracle_autonomous_database_clone_from_backup.test.database_version
  database_workload                = azurerm_oracle_autonomous_database_clone_from_backup.test.database_workload
  display_name                     = azurerm_oracle_autonomous_database_clone_from_backup.test.display_name
  license_model                    = azurerm_oracle_autonomous_database_clone_from_backup.test.license_model
  auto_scaling_enabled             = azurerm_oracle_autonomous_database_clone_from_backup.test.auto_scaling_enabled
  auto_scaling_for_storage_enabled = azurerm_oracle_autonomous_database_clone_from_backup.test.auto_scaling_for_storage_enabled
  mtls_connection_required         = azurerm_oracle_autonomous_database_clone_from_backup.test.mtls_connection_required
  national_character_set           = azurerm_oracle_autonomous_database_clone_from_backup.test.national_character_set
  subnet_id                        = azurerm_oracle_autonomous_database_clone_from_backup.test.subnet_id
  virtual_network_id               = azurerm_oracle_autonomous_database_clone_from_backup.test.virtual_network_id
  tags                             = azurerm_oracle_autonomous_database_clone_from_backup.test.tags
}
`, r.complete(data))
}

func (r OracleAutonomousDatabaseCloneFromBackupResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_oracle_autonomous_database_clone_from_backup" "test" {
  name                = "ADB%[2]dclone"
  resource_group_name = azurerm_oracle_autonomous_database.test.resource_group_name
  location            = azurerm_oracle_autonomous_database.test.location

  source_autonomous_database_id = azurerm_oracle_autonomous_database.test.id
  clone_type                    = "Metadata"

  admin_password                   = "BEstrO0ng_#11"
  backup_retention_period_in_days  = 7
  character_set                    = "AL32UTF8"
  compute_count                    = 2.0
  compute_model                    = "ECPU"
  data_storage_size_in_tb          = 1
  database_version                 = "19c"
  database_workload                = "OLTP"
  display_name                     = "ADB%[2]dclone"
  license_model                    = "LicenseIncluded"
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = true
  mtls_connection_required         = false
  national_character_set           = "AL16UTF16"
  subnet_id                        = azurerm_oracle_autonomous_database.test.subnet_id
  virtual_network_id               = azurerm_oracle_autonomous_database.test.virtual_network_id
  customer_contacts                = ["test@test.com"]

  tags = {
    Environment = "Test"
    Purpose     = "BackupTimestampClone"
  }
}
`, AdbsRegularResource{}.basic(data), data.RandomInteger)
}
