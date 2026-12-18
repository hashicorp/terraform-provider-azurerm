---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_database_sensitivity_label"
description: |-
  Lists MSSQL Managed Database Sensitivity Labels.
---

# List resource: azurerm_mssql_managed_database_sensitivity_label

Lists the current sensitivity labels assigned to columns in an MSSQL Managed Database.

## Example Usage

### List all sensitivity labels in a managed database

```hcl
list "azurerm_mssql_managed_database_sensitivity_label" "example" {
  provider         = azurerm
  include_resource = true
  config {
    managed_database_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resource-group/providers/Microsoft.Sql/managedInstances/example-sqlmi/databases/example-db"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `managed_database_id` - (Required) The ID of the MSSQL Managed Database whose sensitivity labels should be listed.
