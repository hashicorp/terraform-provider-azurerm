---
subcategory: "Search"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_search_service_datasource_sql"
description: |-
  Manages a Search Service SQL Data Source.
---

# azurerm_search_service_datasource_sql

Manages a Search Service SQL Data Source.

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

resource "azurerm_mssql_server" "example" {
  name                         = "example-sql-server"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  version                      = "12.0"
  administrator_login          = "4dm1n157r470r"
  administrator_login_password = "4-v3ry-53cr37-p455w0rd"
}

resource "azurerm_mssql_database" "example" {
  name      = "example-db"
  server_id = azurerm_mssql_server.example.id
  sku_name  = "Basic"
}

resource "azurerm_search_service_datasource_sql" "example" {
  name                         = "example-search-service-datasource-sql"
  search_service_endpoint      = azurerm_search_service.example.endpoint
  table_or_view_name           = "dbo.Hotels"
  connection_string_wo         = "Server=tcp:${azurerm_mssql_server.example.fully_qualified_domain_name},1433;Database=${azurerm_mssql_database.example.name};User ID=${azurerm_mssql_server.example.administrator_login};Password=${azurerm_mssql_server.example.administrator_login_password};Trusted_Connection=False;Encrypt=True;Connection Timeout=30;"
  connection_string_wo_version = 1
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the Search Service SQL Data Source. Changing this forces a new resource to be created.

~> **Note:** The `name` must be 2-128 characters long, start and end with a lowercase letter or digit, and contain only lowercase letters, digits, or dashes.

* `search_service_endpoint` - (Required) The endpoint of the Search Service in which this SQL Data Source should be created. Changing this forces a new resource to be created.

~> **Note:** The `search_service_endpoint` must use HTTPS and must not end with a trailing `/`.

* `connection_string_wo` - (Required, Write-Only) The connection string to the Azure SQL Database.

~> **Note:** Use `Server` or `Data Source` for SQL Server authentication, or `ResourceId` for managed identity authentication. Both formats require `Database` or `Initial Catalog`. The provider matches these keywords case-insensitively and requires `=` immediately after each keyword (for example, `Database=mydb`, not `Database = mydb`).

* `connection_string_wo_version` - (Required) An integer value used to trigger an update for `connection_string_wo`.

~> **Note:** `connection_string_wo_version` must be `1` or greater and should be incremented when updating `connection_string_wo`.

* `table_or_view_name` - (Required) The name of the Azure SQL table or view from which to read data.

~> **Note:** `table_or_view_name` can only contain letters, numbers, spaces, underscores (`_`), dots (`.`), single dashes (`-`), and square brackets (`[]`).

* `description` - (Optional) A description for this Search Service SQL Data Source.

* `encryption_key` - (Optional) An `encryption_key` block as defined below. Changing this forces a new resource to be created.

* `high_water_mark_column_name` - (Optional) The name of the high water mark column used for change detection. Cannot be set when `sql_integrated_change_tracking_enabled` is `true`.

* `soft_delete_column_name` - (Optional) The name of the column that indicates soft deletion of a row.

* `soft_delete_marker_value` - (Optional) The value in the `soft_delete_column_name` column that indicates a soft-deleted row.

~> **Note:** `soft_delete_column_name` is required when `soft_delete_marker_value` is specified.

* `sql_integrated_change_tracking_enabled` - (Optional) Specifies whether SQL integrated change tracking is enabled for change detection. Cannot be `true` when `high_water_mark_column_name` is set.

~> **Note:** When `sql_integrated_change_tracking_enabled` is set to `true`, SQL Change Tracking must already be enabled on both the Azure SQL Database and the target table specified by `table_or_view_name` (which must exist and have a single-valued, non-clustered primary key).

---

An `encryption_key` block supports the following:

* `key_vault_key_id` - (Required) The ID of the Key Vault Key used for encryption.

* `client_id` - (Optional) The Client ID of the Microsoft Entra ID application used for authentication.

~> **Note:** `client_id` and `client_secret` must be specified together.

* `client_secret` - (Optional) The Client Secret of the Microsoft Entra ID application used for authentication.

-> **Note:** If `client_id` and `client_secret` are not specified, the system-assigned managed identity of the Search Service is used for authentication. User-assigned managed identity is not supported at this time.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Search Service SQL Data Source.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Search Service SQL Data Source.
* `read` - (Defaults to 5 minutes) Used when retrieving the Search Service SQL Data Source.
* `update` - (Defaults to 30 minutes) Used when updating the Search Service SQL Data Source.
* `delete` - (Defaults to 30 minutes) Used when deleting the Search Service SQL Data Source.

## Import

A Search Service SQL Data Source can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_search_service_datasource_sql.example https://searchservice1.search.windows.net/datasources/datasource1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Search` - 2025-09-01
