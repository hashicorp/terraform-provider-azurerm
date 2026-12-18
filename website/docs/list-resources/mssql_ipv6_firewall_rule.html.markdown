---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_ipv6_firewall_rule"
description: |-
  Lists Azure SQL IPv6 Firewall Rule resources.
---

# List resource: azurerm_mssql_ipv6_firewall_rule

Lists Azure SQL IPv6 Firewall Rule resources.

## Example Usage

### List Azure SQL IPv6 Firewall Rules in a MSSQL Server

```hcl
list "azurerm_mssql_ipv6_firewall_rule" "example" {
  provider = azurerm
  config {
    mssql_server_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myresourcegroup/providers/Microsoft.Sql/servers/myserver"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `mssql_server_id` - (Required) The ID of the MSSQL Server to query.
