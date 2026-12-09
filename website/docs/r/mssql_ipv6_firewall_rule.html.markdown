---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_ipv6_firewall_rule"
description: |-
  Manages an Azure SQL IPv6 Firewall Rule.
---

# azurerm_mssql_ipv6_firewall_rule

Manages an Azure SQL IPv6 Firewall Rule.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_mssql_server" "example" {
  name                         = "example-sqlserver"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  version                      = "12.0"
  administrator_login          = "4dm1n157r470r"
  administrator_login_password = "4-v3ry-53cr37-p455w0rd"
}

resource "azurerm_mssql_ipv6_firewall_rule" "example" {
  name               = "example-ipv6-firewall-rule"
  mssql_server_id    = azurerm_mssql_server.example.id
  start_ipv6_address = "2001:0db8:0000:0000:0000:0000:0000:0001"
  end_ipv6_address   = "2001:0db8:0000:0000:0000:0000:0000:0010"
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Azure SQL IPv6 Firewall Rule. Changing this forces a new resource to be created.

* `mssql_server_id` - (Required) The ID of the MSSQL Server. Changing this forces a new resource to be created.

* `end_ipv6_address` - (Required) The ending IPv6 address to allow through the firewall for this rule.

* `start_ipv6_address` - (Required) The starting IPv6 address to allow through the firewall for this rule.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Azure SQL IPv6 Firewall Rule.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Azure SQL IPv6 Firewall Rule.
* `read` - (Defaults to 5 minutes) Used when retrieving the Azure SQL IPv6 Firewall Rule.
* `update` - (Defaults to 30 minutes) Used when updating the Azure SQL IPv6 Firewall Rule.
* `delete` - (Defaults to 30 minutes) Used when deleting the Azure SQL IPv6 Firewall Rule.

## Import

Azure SQL IPv6 Firewall Rules can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_mssql_ipv6_firewall_rule.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myresourcegroup/providers/Microsoft.Sql/servers/myserver/ipv6FirewallRules/rule1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Sql` - 2025-01-01
