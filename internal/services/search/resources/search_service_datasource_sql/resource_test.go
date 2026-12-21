// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service_datasource_sql_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/data-plane/search/2025-09-01/datasources"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	searchclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/search/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SearchServiceDatasourceSqlResource struct{}

func TestAccSearchServiceDatasourceSql_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_virtualMachine(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.virtualMachine(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_managedInstance(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "=0.13.1",
				Source:            "registry.terraform.io/hashicorp/time",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: r.managedInstance(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.RequiresImportErrorStep(r.requiresImport),
		},
	})
}

func TestAccSearchServiceDatasourceSql_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.complete(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
			{
				Config: r.complete(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_encryptionKey(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.withEncryptionKey(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_encryptionKeyWithAppCredentials(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		ExternalProviders: map[string]resource.ExternalProvider{
			"azuread": {
				VersionConstraint: "=3.4.0",
				Source:            "registry.terraform.io/hashicorp/azuread",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: r.withEncryptionKeyAndAppCredentials(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version", "encryption_key.0.client_secret"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_writeOnlyConnectionStringUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.writeOnlyConnectionString(data, 30, 1),
				Check:  check.That(data.ResourceName).ExistsInAzure(r),
			},
			data.ImportStep("connection_string_wo_version"),
			{
				Config: r.writeOnlyConnectionString(data, 60, 2),
				Check:  check.That(data.ResourceName).ExistsInAzure(r),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceSql_integratedChangeTrackingConflictError(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_sql", "test")
	r := SearchServiceDatasourceSqlResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config:      r.integratedChangeTrackingWithHighWaterMark(data),
				ExpectError: regexp.MustCompile("`high_water_mark_column_name` cannot be set when `sql_integrated_change_tracking_enabled` is `true`"),
			},
			{
				Config:      r.integratedChangeTrackingWithSoftDelete(data),
				ExpectError: regexp.MustCompile("`soft_delete_column_name` cannot be set when `sql_integrated_change_tracking_enabled` is `true`"),
			},
		},
	})
}

func (r SearchServiceDatasourceSqlResource) Exists(ctx context.Context, c sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := datasources.ParseDatasourceID(state.ID)
	if err != nil {
		return nil, err
	}

	client := searchclient.From(c).SearchDataPlaneClient.DataSources.Clone(id.BaseURI)

	resp, err := client.Get(ctx, *id, datasources.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (SearchServiceDatasourceSqlResource) searchTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-search-%[1]d"
  location = "%[2]s"
}

resource "azurerm_search_service" "test" {
  name                        = "acctestsearch%[1]d"
  resource_group_name         = azurerm_resource_group.test.name
  location                    = azurerm_resource_group.test.location
  sku                         = "standard"
  authentication_failure_mode = "http403"

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "current_user_search" {
  scope                = azurerm_search_service.test.id
  role_definition_name = "Search Service Contributor"
  principal_id         = data.azurerm_client_config.current.object_id
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r SearchServiceDatasourceSqlResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_server" "test" {
  name                         = "acctestsqlsrv%s"
  resource_group_name          = azurerm_resource_group.test.name
  location                     = azurerm_resource_group.test.location
  version                      = "12.0"
  administrator_login          = "missadministrator"
  administrator_login_password = "AdminPassword123!"
}

resource "azurerm_mssql_database" "test" {
  name      = "acctestdb%d"
  server_id = azurerm_mssql_server.test.id
  sku_name  = "Basic"
}
`, r.searchTemplate(data), data.RandomString, data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) networkTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  address_space       = ["10.0.0.0/16"]
}
`, r.searchTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) virtualMachine(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_subnet" "test" {
  name                 = "sqlvm-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/24"]
}

resource "azurerm_public_ip" "test" {
  name                = "acctest-pip-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  domain_name_label   = "acctestsqlvm%[2]d"
}

resource "azurerm_network_interface" "test" {
  name                = "acctest-nic-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
    public_ip_address_id          = azurerm_public_ip.test.id
  }
}

resource "azurerm_windows_virtual_machine" "test" {
  name                  = "acctest-vm-%[2]d"
  computer_name         = "winhost01"
  location              = azurerm_resource_group.test.location
  resource_group_name   = azurerm_resource_group.test.name
  size                  = "Standard_D2s_v5"
  network_interface_ids = [azurerm_network_interface.test.id]
  admin_username        = "testadmin"
  admin_password        = "AdminPassword123!"

  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Standard_LRS"
  }

  source_image_reference {
    publisher = "MicrosoftSQLServer"
    offer     = "sql2022-ws2022"
    sku       = "sqldev-gen2"
    version   = "latest"
  }
}

resource "azurerm_mssql_virtual_machine" "test" {
  virtual_machine_id               = azurerm_windows_virtual_machine.test.id
  sql_license_type                 = "PAYG"
  sql_connectivity_type            = "PUBLIC"
  sql_connectivity_port            = 1433
  sql_connectivity_update_username = "sqlloginupdate"
  sql_connectivity_update_password = "AdminPassword123!"
}

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%[2]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "sys.tables"
  connection_string_wo         = "Server=tcp:${azurerm_public_ip.test.fqdn},${azurerm_mssql_virtual_machine.test.sql_connectivity_port};Database=master;User ID=${azurerm_mssql_virtual_machine.test.sql_connectivity_update_username};Password=${azurerm_mssql_virtual_machine.test.sql_connectivity_update_password};Encrypt=True;"
  connection_string_wo_version = 1

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.networkTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) managedInstance(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      # SQL Managed Instance leaves a network intent policy during teardown.
      prevent_deletion_if_contains_resources = false
    }
  }
}

%[1]s

resource "azurerm_subnet" "test" {
  name                 = "sqlmi-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/24"]

  delegation {
    name = "sqlmi"

    service_delegation {
      name    = "Microsoft.Sql/managedInstances"
      actions = ["Microsoft.Network/virtualNetworks/subnets/join/action", "Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action", "Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action"]
    }
  }
}

resource "azurerm_network_security_group" "test" {
  name                = "acctest-nsg-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_route_table" "test" {
  name                = "acctest-routes-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  lifecycle {
    ignore_changes = [route]
  }
}

resource "azurerm_subnet_network_security_group_association" "test" {
  subnet_id                 = azurerm_subnet.test.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_subnet_route_table_association" "test" {
  subnet_id      = azurerm_subnet.test.id
  route_table_id = azurerm_route_table.test.id
}

resource "time_sleep" "wait_for_sql_mi_subnet_settle" {
  depends_on = [
    azurerm_subnet_network_security_group_association.test,
    azurerm_subnet_route_table_association.test,
  ]

  destroy_duration = "15m"
}

resource "azurerm_mssql_managed_instance" "test" {
  name                         = "acctestsqlmi%[2]d"
  location                     = azurerm_resource_group.test.location
  resource_group_name          = azurerm_resource_group.test.name
  subnet_id                    = azurerm_subnet.test.id
  license_type                 = "BasePrice"
  sku_name                     = "GP_Gen5"
  storage_size_in_gb           = 32
  vcores                       = 4
  public_data_endpoint_enabled = true
  administrator_login          = "missadministrator"
  administrator_login_password = "AdminPassword123!"

  depends_on = [time_sleep.wait_for_sql_mi_subnet_settle]
}

resource "azurerm_mssql_managed_database" "test" {
  name                = "acctestdb%[2]d"
  managed_instance_id = azurerm_mssql_managed_instance.test.id
}

locals {
  public_fqdn = replace(azurerm_mssql_managed_instance.test.fqdn, azurerm_mssql_managed_instance.test.name, "${azurerm_mssql_managed_instance.test.name}.public")
}

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%[2]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${local.public_fqdn},3342;Database=${azurerm_mssql_managed_database.test.name};User ID=${azurerm_mssql_managed_instance.test.administrator_login};Password=${azurerm_mssql_managed_instance.test.administrator_login_password};Encrypt=True;"
  connection_string_wo_version = 1

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.networkTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_search_service_datasource_sql" "import" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1
}
`, r.basic(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "[dbo].[HotelsView]"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1
  description                  = "test description"
  high_water_mark_column_name  = "RowVersion"
  soft_delete_column_name      = "IsDeleted"
  soft_delete_marker_value     = "true"

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) encryptionKeyTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%[2]s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7
  purge_protection_enabled   = true
  rbac_authorization_enabled = true
}

resource "azurerm_role_assignment" "current_user_keyvault" {
  scope                = azurerm_key_vault.test.id
  role_definition_name = "Key Vault Administrator"
  principal_id         = data.azurerm_client_config.current.object_id
}

resource "azurerm_role_assignment" "search_keyvault" {
  scope                = azurerm_key_vault.test.id
  role_definition_name = "Key Vault Crypto Service Encryption User"
  principal_id         = azurerm_search_service.test.identity[0].principal_id
}

resource "azurerm_key_vault_key" "test" {
  name         = "acctestkvkey%[2]s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]

  depends_on = [azurerm_role_assignment.current_user_keyvault]
}
`, r.template(data), data.RandomString)
}

func (r SearchServiceDatasourceSqlResource) withEncryptionKey(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1

  encryption_key {
    key_vault_key_id = azurerm_key_vault_key.test.id
  }

  depends_on = [azurerm_role_assignment.current_user_search, azurerm_role_assignment.search_keyvault]
}
`, r.encryptionKeyTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) withEncryptionKeyAndAppCredentials(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

provider "azuread" {}

%[1]s

resource "azuread_application" "test" {
  display_name = "acctestspa%[2]d"
}

resource "azuread_service_principal" "test" {
  client_id = azuread_application.test.client_id
}

resource "azuread_service_principal_password" "test" {
  service_principal_id = azuread_service_principal.test.id
}

resource "azurerm_role_assignment" "app_keyvault" {
  scope                = azurerm_key_vault.test.id
  role_definition_name = "Key Vault Crypto Service Encryption User"
  principal_id         = azuread_service_principal.test.object_id
}

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%[2]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1

  encryption_key {
    key_vault_key_id = azurerm_key_vault_key.test.id
    client_id        = azuread_service_principal.test.client_id
    client_secret    = azuread_service_principal_password.test.value
  }

  depends_on = [azurerm_role_assignment.current_user_search, azurerm_role_assignment.search_keyvault, azurerm_role_assignment.app_keyvault]
}
`, r.encryptionKeyTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) writeOnlyConnectionString(data acceptance.TestData, connectionTimeout int, version int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault" "wo_test" {
  name                       = "accwotest%s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7
  rbac_authorization_enabled = false

  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = data.azurerm_client_config.current.object_id

    secret_permissions = [
      "Get",
      "Delete",
      "List",
      "Purge",
      "Recover",
      "Set",
    ]
  }
}

resource "azurerm_key_vault_secret" "wo_test" {
  name         = "connection-string"
  value        = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=%d;"
  key_vault_id = azurerm_key_vault.wo_test.id
}

ephemeral "azurerm_key_vault_secret" "wo_test" {
  name         = azurerm_key_vault_secret.wo_test.name
  key_vault_id = azurerm_key_vault.wo_test.id
}

resource "azurerm_search_service_datasource_sql" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = ephemeral.azurerm_key_vault_secret.wo_test.value
  connection_string_wo_version = %d

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomString, connectionTimeout, data.RandomInteger, version)
}

func (r SearchServiceDatasourceSqlResource) integratedChangeTrackingWithHighWaterMark(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_sql" "test" {
  name                                   = "acctestds%d"
  search_service_endpoint                = azurerm_search_service.test.endpoint
  table_or_view_name                     = "dbo.Hotels"
  connection_string_wo                   = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version           = 1
  high_water_mark_column_name            = "RowVersion"
  sql_integrated_change_tracking_enabled = true

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceSqlResource) integratedChangeTrackingWithSoftDelete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_sql" "test" {
  name                                   = "acctestds%d"
  search_service_endpoint                = azurerm_search_service.test.endpoint
  table_or_view_name                     = "dbo.Hotels"
  connection_string_wo                   = "Server=tcp:${azurerm_mssql_server.test.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.test.name};User ID=${azurerm_mssql_server.test.administrator_login};Password=${azurerm_mssql_server.test.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version           = 1
  soft_delete_column_name                = "IsDeleted"
  soft_delete_marker_value               = "true"
  sql_integrated_change_tracking_enabled = true

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}
