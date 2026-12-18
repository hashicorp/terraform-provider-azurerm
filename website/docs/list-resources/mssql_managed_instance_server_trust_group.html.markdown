---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_instance_server_trust_group"
description: |-
  Lists Azure SQL Managed Instance Server Trust Group resources.
---

# List resource: azurerm_mssql_managed_instance_server_trust_group

Lists Azure SQL Managed Instance Server Trust Group resources.

## Example Usage

### List Server Trust Groups in a Resource Group and Location

```hcl
list "azurerm_mssql_managed_instance_server_trust_group" "example" {
  provider = azurerm
  config {
    resource_group_name = "example-resources"
    location            = "West Europe"
  }
}
```

### List Server Trust Groups by Managed Instance

```hcl
list "azurerm_mssql_managed_instance_server_trust_group" "example" {
  provider = azurerm
  config {
    managed_instance_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.Sql/managedInstances/example-mi"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `location` - (Optional) The Azure Region to query.

~> **Note:** `location` must be specified together with `resource_group_name`, and conflicts with `managed_instance_id`. Exactly one of `location` or `managed_instance_id` must be specified.

* `managed_instance_id` - (Optional) The ID of the Azure SQL Managed Instance to query.

~> **Note:** `managed_instance_id` conflicts with `location`, `resource_group_name`, and `subscription_id`. Exactly one of `location` or `managed_instance_id` must be specified.

* `resource_group_name` - (Optional) The name of the Resource Group to query.

~> **Note:** `resource_group_name` must be specified together with `location`, and conflicts with `managed_instance_id`.

* `subscription_id` - (Optional) The Subscription ID to query. Defaults to the value specified in the Provider Configuration.

~> **Note:** `subscription_id` conflicts with `managed_instance_id`.
