// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package postgresql_flexible_server_backup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/postgresql/2026-10-01/backupautomaticandondemands"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	postgresclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/postgres/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type PostgresqlFlexibleServerBackupResource struct{}

func TestAccPostgresqlFlexibleServerBackup_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_postgresql_flexible_server_backup", "test")
	r := PostgresqlFlexibleServerBackupResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccPostgresqlFlexibleServerBackup_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_postgresql_flexible_server_backup", "test")
	r := PostgresqlFlexibleServerBackupResource{}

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

func TestAccPostgresqlFlexibleServerBackup_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_postgresql_flexible_server_backup", "test")
	r := PostgresqlFlexibleServerBackupResource{}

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

func (r PostgresqlFlexibleServerBackupResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := backupautomaticandondemands.ParseBackupID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := postgresclient.From(clients).BackupsClient.BackupsAutomaticAndOnDemandGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r PostgresqlFlexibleServerBackupResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_postgresql_flexible_server_backup" "test" {
  name      = "acctest-pfsb-%d"
  server_id = azurerm_postgresql_flexible_server.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r PostgresqlFlexibleServerBackupResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_postgresql_flexible_server_backup" "import" {
  name      = azurerm_postgresql_flexible_server_backup.test.name
  server_id = azurerm_postgresql_flexible_server_backup.test.server_id
}
`, r.basic(data))
}

func (r PostgresqlFlexibleServerBackupResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-postgresql-%d"
  location = "%s"
}

resource "azurerm_postgresql_flexible_server" "test" {
  name                   = "acctest-fs-%d"
  resource_group_name    = azurerm_resource_group.test.name
  location               = azurerm_resource_group.test.location
  administrator_login    = "adminTerraform"
  administrator_password = "QAZwsx123"
  version                = "16"
  sku_name               = "GP_Standard_D2ds_v5"
  zone                   = "2"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
