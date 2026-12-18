---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_database_sensitivity_label"
description: |-
  Manages a sensitivity label on an MSSQL Managed Database column.
---

# azurerm_mssql_managed_database_sensitivity_label

Manages a sensitivity label on an MSSQL Managed Database column.

-> **Note:** The schema, table, and column must already exist in the managed database before applying a sensitivity label.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resource-group"
  location = "West Europe"
}

resource "azurerm_virtual_network" "example" {
  name                = "example-vnet"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  address_space       = ["10.0.0.0/16"]
}

resource "azurerm_subnet" "example" {
  name                 = "example-subnet"
  resource_group_name  = azurerm_resource_group.example.name
  virtual_network_name = azurerm_virtual_network.example.name
  address_prefixes     = ["10.0.2.0/24"]
}

resource "azurerm_mssql_managed_instance" "example" {
  name                = "example-sqlmi"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  license_type       = "BasePrice"
  sku_name           = "GP_Gen5"
  storage_size_in_gb = 32
  subnet_id          = azurerm_subnet.example.id
  vcores             = 4

  administrator_login          = "mradministrator"
  administrator_login_password = "ChangeMe123!"
}

resource "azurerm_mssql_managed_database" "example" {
  name                = "example-db"
  managed_instance_id = azurerm_mssql_managed_instance.example.id
}

resource "azurerm_mssql_managed_database_sensitivity_label" "example" {
  column_name         = "EmailAddress"
  managed_database_id = azurerm_mssql_managed_database.example.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  label_name          = "Confidential"
  information_type    = "Email"
  rank                = "High"
}
```

## Arguments Reference

The following arguments are supported:

* `column_name` - (Required) The name of the column to classify. Changing this forces a new resource to be created.

* `managed_database_id` - (Required) The ID of the MSSQL Managed Database containing the column. Changing this forces a new resource to be created.

* `schema_name` - (Required) The name of the schema containing the table. Changing this forces a new resource to be created.

* `table_name` - (Required) The name of the table containing the column. Changing this forces a new resource to be created.

---

* `information_type` - (Optional) The type of information stored in the column.

* `information_type_id` - (Optional) The UUID of the information type.

* `label_id` - (Optional) The UUID of the sensitivity label.

* `label_name` - (Optional) The name of the sensitivity label assigned to the column.

~> **Note:** At least one of `information_type` or `label_name` must be specified.

* `rank` - (Optional) The sensitivity rank of the column. Possible values are `Critical`, `High`, `Low`, and `Medium`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the MSSQL Managed Database Sensitivity Label.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the MSSQL Managed Database Sensitivity Label.
* `read` - (Defaults to 5 minutes) Used when retrieving the MSSQL Managed Database Sensitivity Label.
* `update` - (Defaults to 30 minutes) Used when updating the MSSQL Managed Database Sensitivity Label.
* `delete` - (Defaults to 30 minutes) Used when deleting the MSSQL Managed Database Sensitivity Label.

## Import

MSSQL Managed Database Sensitivity Labels can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_mssql_managed_database_sensitivity_label.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resource-group/providers/Microsoft.Sql/managedInstances/example-sqlmi/databases/example-db/schemas/SalesLT/tables/Customer/columns/EmailAddress/sensitivityLabels/current
```

-> **Note:** The resource ID must end in `/sensitivityLabels/current`. Recommended sensitivity labels cannot be imported.

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Sql` - 2025-01-01
