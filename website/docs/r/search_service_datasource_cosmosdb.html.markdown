---
subcategory: "Search"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_search_service_datasource_cosmosdb"
description: |-
  Manages a Search Service Cosmos DB Data Source.
---

# azurerm_search_service_datasource_cosmosdb

Manages a Search Service Cosmos DB Data Source for Azure Cosmos DB for NoSQL.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resource-group"
  location = "West Europe"
}

resource "azurerm_search_service" "example" {
  name                        = "example-search-service"
  resource_group_name         = azurerm_resource_group.example.name
  location                    = azurerm_resource_group.example.location
  sku                         = "standard"
  authentication_failure_mode = "http403"
}

resource "azurerm_cosmosdb_account" "example" {
  name                = "example-cosmosdb-account"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  offer_type          = "Standard"
  kind                = "GlobalDocumentDB"

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = azurerm_resource_group.example.location
    failover_priority = 0
  }
}

resource "azurerm_cosmosdb_sql_database" "example" {
  name                = "example-cosmosdb-sql-database"
  resource_group_name = azurerm_resource_group.example.name
  account_name        = azurerm_cosmosdb_account.example.name
}

resource "azurerm_cosmosdb_sql_container" "example" {
  name                = "example-cosmosdb-sql-container"
  resource_group_name = azurerm_resource_group.example.name
  account_name        = azurerm_cosmosdb_account.example.name
  database_name       = azurerm_cosmosdb_sql_database.example.name
  partition_key_paths = ["/id"]
}

resource "azurerm_search_service_datasource_cosmosdb" "example" {
  name                         = "example-search-service-datasource-cosmos-db"
  search_service_endpoint      = azurerm_search_service.example.endpoint
  container_name               = azurerm_cosmosdb_sql_container.example.name
  connection_string_wo         = "AccountEndpoint=${azurerm_cosmosdb_account.example.endpoint};AccountKey=${azurerm_cosmosdb_account.example.primary_key};Database=${azurerm_cosmosdb_sql_database.example.name}"
  connection_string_wo_version = 1
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the Search Service Cosmos DB Data Source. Changing this forces a new resource to be created.

~> **Note:** The `name` must be 2-128 characters long, start and end with a lowercase letter or digit, and contain only lowercase letters, digits, or dashes.

* `search_service_endpoint` - (Required) The endpoint of the Search Service in which this Cosmos DB Data Source should be created. Changing this forces a new resource to be created.

~> **Note:** The `search_service_endpoint` must use HTTPS and must not end with a trailing `/`.

* `connection_string_wo` - (Required, Write-Only) The connection string to the Azure Cosmos DB for NoSQL account.

~> **Note:** Supported formats are semicolon-separated (`;`) key-value pairs in one of the following forms: `AccountEndpoint=https://[your account name].documents.azure.com;AccountKey=[your account key];Database=[your database id]` or a managed identity connection string such as `ResourceId=[resource ID string];Database=[your database id];` (optionally with `IdentityAuthType=AccessToken;`). `ResourceId` cannot be combined with `AccountEndpoint` or `AccountKey`.

* `connection_string_wo_version` - (Required) An integer value used to trigger an update for `connection_string_wo`.

~> **Note:** `connection_string_wo_version` must be `1` or greater and should be incremented when updating `connection_string_wo`.

* `container_name` - (Required) The name of the Azure Cosmos DB container from which to read data.

~> **Note:** The `container_name` must be 1-255 characters long.

* `container_query` - (Optional) A SQL query string that filters, flattens, or transforms documents retrieved from the Cosmos DB container.

~> **Note:** When used with change tracking, `container_query` must include a `WHERE` clause such as `SELECT * FROM c WHERE c._ts >= @HighWaterMark ORDER BY c._ts`.

* `description` - (Optional) A description for this Search Service Cosmos DB Data Source.

* `encryption_key` - (Optional) An `encryption_key` block as defined below. Changing this forces a new resource to be created.

* `high_water_mark_column_name` - (Optional) The name of the column used for high water mark change detection.

* `soft_delete_column_name` - (Optional) The name of the column that indicates soft deletion of a document.

* `soft_delete_marker_value` - (Optional) The value in the `soft_delete_column_name` column that indicates a soft-deleted document.

~> **Note:** `soft_delete_column_name` is required when `soft_delete_marker_value` is specified.

---

An `encryption_key` block supports the following:

* `key_vault_key_id` - (Required) The ID of the Key Vault Key used for encryption.

* `client_id` - (Optional) The Client ID of the Microsoft Entra ID application used for authentication.

~> **Note:** `client_id` and `client_secret` must be specified together.

* `client_secret` - (Optional) The Client Secret of the Microsoft Entra ID application used for authentication.

-> **Note:** If `client_id` and `client_secret` are not specified, the system-assigned managed identity of the Search Service is used for authentication. User-assigned managed identity is not supported at this time.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Search Service Cosmos DB Data Source.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Search Service Cosmos DB Data Source.
* `read` - (Defaults to 5 minutes) Used when retrieving the Search Service Cosmos DB Data Source.
* `update` - (Defaults to 30 minutes) Used when updating the Search Service Cosmos DB Data Source.
* `delete` - (Defaults to 30 minutes) Used when deleting the Search Service Cosmos DB Data Source.

## Import

A Search Service Cosmos DB Data Source can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_search_service_datasource_cosmosdb.example https://searchservice1.search.windows.net/datasources/datasource1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Search` - 2025-09-01
