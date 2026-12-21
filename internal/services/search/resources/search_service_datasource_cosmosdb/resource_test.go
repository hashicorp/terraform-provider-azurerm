// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service_datasource_cosmosdb_test

import (
	"context"
	"fmt"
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

type SearchServiceDatasourceCosmosDBResource struct{}

func TestAccSearchServiceDatasourceCosmosDB_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_managedIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.managedIdentity(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func TestAccSearchServiceDatasourceCosmosDB_encryptionKey(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_encryptionKeyWithAppCredentials(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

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

func TestAccSearchServiceDatasourceCosmosDB_writeOnlyConnectionStringUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_search_service_datasource_cosmosdb", "test")
	r := SearchServiceDatasourceCosmosDBResource{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		Steps: []resource.TestStep{
			{
				Config: r.writeOnlyConnectionString(data, "azurerm_cosmosdb_account.test.primary_key", 1),
				Check:  check.That(data.ResourceName).ExistsInAzure(r),
			},
			data.ImportStep("connection_string_wo_version"),
			{
				Config: r.writeOnlyConnectionString(data, "azurerm_cosmosdb_account.test.secondary_key", 2),
				Check:  check.That(data.ResourceName).ExistsInAzure(r),
			},
			data.ImportStep("connection_string_wo_version"),
		},
	})
}

func (r SearchServiceDatasourceCosmosDBResource) Exists(ctx context.Context, c sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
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

func (SearchServiceDatasourceCosmosDBResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "test" {}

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
  principal_id         = data.azurerm_client_config.test.object_id
}

resource "azurerm_cosmosdb_account" "test" {
  name                = "acctestcosmos%[3]s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  offer_type          = "Standard"
  kind                = "GlobalDocumentDB"

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = azurerm_resource_group.test.location
    failover_priority = 0
  }
}

resource "azurerm_cosmosdb_sql_database" "test" {
  name                = "acctestcosmosdb%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  account_name        = azurerm_cosmosdb_account.test.name
}

resource "azurerm_cosmosdb_sql_container" "test" {
  name                = "acctestcosmoscontainer%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  account_name        = azurerm_cosmosdb_account.test.name
  database_name       = azurerm_cosmosdb_sql_database.test.name
  partition_key_paths = ["/id"]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (r SearchServiceDatasourceCosmosDBResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${azurerm_cosmosdb_account.test.primary_key};Database=${azurerm_cosmosdb_sql_database.test.name}"
  connection_string_wo_version = 1

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceCosmosDBResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_search_service_datasource_cosmosdb" "import" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${azurerm_cosmosdb_account.test.primary_key};Database=${azurerm_cosmosdb_sql_database.test.name}"
  connection_string_wo_version = 1
}
`, r.basic(data), data.RandomInteger)
}

func (r SearchServiceDatasourceCosmosDBResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_cosmosdb_sql_container" "test2" {
  name                = "acctestcosmoscontainer%[2]d-2"
  resource_group_name = azurerm_resource_group.test.name
  account_name        = azurerm_cosmosdb_account.test.name
  database_name       = azurerm_cosmosdb_sql_database.test.name
  partition_key_paths = ["/id"]
}

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%[2]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test2.name
  container_query              = "SELECT * FROM c WHERE c._ts >= @HighWaterMark ORDER BY c._ts"
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${azurerm_cosmosdb_account.test.primary_key};Database=${azurerm_cosmosdb_sql_database.test.name}"
  connection_string_wo_version = 1
  description                  = "test description"
  high_water_mark_column_name  = "_ts"
  soft_delete_column_name      = "IsDeleted"
  soft_delete_marker_value     = "true"

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceCosmosDBResource) managedIdentity(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_role_assignment" "search_cosmos_reader" {
  scope                = azurerm_cosmosdb_account.test.id
  role_definition_name = "Cosmos DB Account Reader Role"
  principal_id         = azurerm_search_service.test.identity[0].principal_id
}

resource "azurerm_cosmosdb_sql_role_assignment" "search_cosmos_data_reader" {
  resource_group_name = azurerm_resource_group.test.name
  account_name        = azurerm_cosmosdb_account.test.name
  role_definition_id  = "${azurerm_cosmosdb_account.test.id}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000001"
  principal_id        = azurerm_search_service.test.identity[0].principal_id
  scope               = azurerm_cosmosdb_account.test.id
}

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "ResourceId=${azurerm_cosmosdb_account.test.id};Database=${azurerm_cosmosdb_sql_database.test.name};IdentityAuthType=AccessToken"
  connection_string_wo_version = 1

  depends_on = [
    azurerm_role_assignment.current_user_search,
    azurerm_role_assignment.search_cosmos_reader,
    azurerm_cosmosdb_sql_role_assignment.search_cosmos_data_reader,
  ]
}
`, r.template(data), data.RandomInteger)
}

func (r SearchServiceDatasourceCosmosDBResource) encryptionKeyTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%[2]s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  tenant_id                  = data.azurerm_client_config.test.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7
  purge_protection_enabled   = true
  rbac_authorization_enabled = true
}

resource "azurerm_role_assignment" "current_user_keyvault" {
  scope                = azurerm_key_vault.test.id
  role_definition_name = "Key Vault Administrator"
  principal_id         = data.azurerm_client_config.test.object_id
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

func (r SearchServiceDatasourceCosmosDBResource) withEncryptionKey(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${azurerm_cosmosdb_account.test.primary_key};Database=${azurerm_cosmosdb_sql_database.test.name}"
  connection_string_wo_version = 1

  encryption_key {
    key_vault_key_id = azurerm_key_vault_key.test.id
  }

  depends_on = [azurerm_role_assignment.current_user_search, azurerm_role_assignment.search_keyvault]
}
`, r.encryptionKeyTemplate(data), data.RandomInteger)
}

func (r SearchServiceDatasourceCosmosDBResource) withEncryptionKeyAndAppCredentials(data acceptance.TestData) string {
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

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%[2]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${azurerm_cosmosdb_account.test.primary_key};Database=${azurerm_cosmosdb_sql_database.test.name}"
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

func (r SearchServiceDatasourceCosmosDBResource) writeOnlyConnectionString(data acceptance.TestData, reference string, version int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

%[2]s

resource "azurerm_search_service_datasource_cosmosdb" "test" {
  name                         = "acctestds%[3]d"
  search_service_endpoint      = azurerm_search_service.test.endpoint
  container_name               = azurerm_cosmosdb_sql_container.test.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.test.endpoint};AccountKey=${ephemeral.azurerm_key_vault_secret.test.value};Database=${azurerm_cosmosdb_sql_database.test.name}"
  connection_string_wo_version = %[4]d

  depends_on = [azurerm_role_assignment.current_user_search]
}
`, r.template(data), acceptance.WriteOnlyKeyVaultSecretFromAttributeTemplate(data, reference), data.RandomInteger, version)
}
