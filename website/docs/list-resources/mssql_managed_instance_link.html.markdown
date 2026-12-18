---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_instance_link"
description: |-
    Lists Managed Instance Link resources.
---

# List resource: azurerm_mssql_managed_instance_link

Lists Managed Instance Link resources.

## Example Usage

Lists all Managed Instance Links on a Managed Instance.

```hcl
list "azurerm_mssql_managed_instance_link" "example" {
  provider = azurerm
  config {
    managed_instance_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.Sql/managedInstances/example-managed-instance"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `managed_instance_id` - (Required) The ID of the Azure SQL Managed Instance to query.
