---
subcategory: "Search"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_search_service_datasource_table_storage"
description: |-
  Manages a Search Service Table Storage Data Source.
---

# azurerm_search_service_datasource_table_storage

Manages a Search Service Table Storage Data Source.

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

resource "azurerm_storage_account" "example" {
  name                     = "examplestorageaccount"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_table" "example" {
  name               = "exampletable"
  storage_account_id = azurerm_storage_account.example.id
}

resource "azurerm_search_service_datasource_table_storage" "example" {
  name                         = "example-search-service-datasource-table-storage"
  search_service_endpoint      = azurerm_search_service.example.endpoint
  storage_table_name           = azurerm_storage_table.example.name
  connection_string_wo         = azurerm_storage_account.example.primary_connection_string
  connection_string_wo_version = 1
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the Search Service Table Storage Data Source. Changing this forces a new resource to be created.

~> **Note:** The `name` must be 2-128 characters long, start and end with a lowercase letter or digit, and contain only lowercase letters, digits, or dashes.

* `search_service_endpoint` - (Required) The endpoint of the Search Service in which this Table Storage Data Source should be created. Changing this forces a new resource to be created.

~> **Note:** The `search_service_endpoint` must use HTTPS and must not end with a trailing `/`.

* `connection_string_wo` - (Required, Write-Only) The connection string to the Azure Table Storage account.

~> **Note:** Write-only arguments require Terraform 1.11 or later.

~> **Note:** `connection_string_wo` must be in one of the following formats: `ResourceId=<resource ID>;`, `DefaultEndpointsProtocol=https;AccountName=<account name>;AccountKey=<account key>;`, or `TableEndpoint=<table endpoint URI>;SharedAccessSignature=<shared access signature>;`.

* `connection_string_wo_version` - (Required) An integer value used to trigger an update for `connection_string_wo`.

~> **Note:** `connection_string_wo_version` must be `1` or greater and should be incremented when updating `connection_string_wo`.

* `storage_table_name` - (Required) The name of the Azure Table Storage table from which to read data.

~> **Note:** The `storage_table_name` must be 3-63 alphanumeric characters long, start with a letter, and cannot be `table`.

* `description` - (Optional) A description for this Search Service Table Storage Data Source.

* `encryption_key` - (Optional) An `encryption_key` block as defined below. Changing this forces a new resource to be created.

* `soft_delete_column_name` - (Optional) The name of the column that indicates soft deletion of a table entity.

* `soft_delete_marker_value` - (Optional) The value in the `soft_delete_column_name` column that indicates a soft-deleted table entity.

~> **Note:** `soft_delete_column_name` is required when `soft_delete_marker_value` is specified.

* `table_query` - (Optional) A query string that filters the entities in the table.

---

An `encryption_key` block supports the following:

* `key_vault_key_id` - (Required) The ID of the Key Vault Key used for encryption.

* `client_id` - (Optional) The Client ID of the Microsoft Entra ID application used for authentication.

~> **Note:** `client_id` and `client_secret` must be specified together.

* `client_secret` - (Optional) The Client Secret of the Microsoft Entra ID application used for authentication.

-> **Note:** If `client_id` and `client_secret` are not specified, the system-assigned managed identity of the Search Service is used for authentication. User-assigned managed identity is not supported at this time.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Search Service Table Storage Data Source.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Search Service Table Storage Data Source.
* `read` - (Defaults to 5 minutes) Used when retrieving the Search Service Table Storage Data Source.
* `update` - (Defaults to 30 minutes) Used when updating the Search Service Table Storage Data Source.
* `delete` - (Defaults to 30 minutes) Used when deleting the Search Service Table Storage Data Source.

## Import

A Search Service Table Storage Data Source can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_search_service_datasource_table_storage.example https://searchservice1.search.windows.net/datasources/datasource1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Search` - 2025-09-01
