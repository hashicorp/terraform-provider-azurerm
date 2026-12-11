---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_instance_server_trust_group"
description: |-
  Manages an Azure SQL Managed Instance Server Trust Group.
---

# azurerm_mssql_managed_instance_server_trust_group

Manages an Azure SQL Managed Instance Server Trust Group.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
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
  address_prefixes     = ["10.0.0.0/24"]

  delegation {
    name = "managedinstancedelegation"

    service_delegation {
      name = "Microsoft.Sql/managedInstances"
      actions = [
        "Microsoft.Network/virtualNetworks/subnets/join/action",
        "Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action",
        "Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action",
      ]
    }
  }
}

resource "azurerm_network_security_group" "example" {
  name                = "example-nsg"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_subnet_network_security_group_association" "example" {
  subnet_id                 = azurerm_subnet.example.id
  network_security_group_id = azurerm_network_security_group.example.id
}

resource "azurerm_route_table" "example" {
  name                = "example-rt"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_subnet_route_table_association" "example" {
  subnet_id      = azurerm_subnet.example.id
  route_table_id = azurerm_route_table.example.id
}

resource "azurerm_mssql_managed_instance" "first" {
  name                         = "example-mi-1"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  license_type                 = "BasePrice"
  sku_name                     = "GP_Gen5"
  storage_size_in_gb           = 32
  subnet_id                    = azurerm_subnet.example.id
  vcores                       = 4
  administrator_login          = "mradministrator"
  administrator_login_password = "thisIsDog11"

  depends_on = [
    azurerm_subnet_network_security_group_association.example,
    azurerm_subnet_route_table_association.example,
  ]
}

resource "azurerm_mssql_managed_instance" "second" {
  name                         = "example-mi-2"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  license_type                 = "BasePrice"
  sku_name                     = "GP_Gen5"
  storage_size_in_gb           = 32
  subnet_id                    = azurerm_subnet.example.id
  vcores                       = 4
  administrator_login          = "mradministrator"
  administrator_login_password = "thisIsDog11"

  depends_on = [
    azurerm_subnet_network_security_group_association.example,
    azurerm_subnet_route_table_association.example,
  ]
}

resource "azurerm_mssql_managed_instance_server_trust_group" "example" {
  name                = "example-server-trust-group"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  managed_instance_ids = [
    azurerm_mssql_managed_instance.first.id,
    azurerm_mssql_managed_instance.second.id,
  ]

  trust_scopes = [
    "GlobalTransactions",
    "ServiceBroker",
  ]
}
```

~> **Note:** Removing a SQL Managed Instance from a Server Trust Group or deleting the Server Trust Group might not immediately revoke trust between the instances. Refer to [Known issues with Azure SQL Managed Instance](https://learn.microsoft.com/azure/azure-sql/managed-instance/doc-changes-updates-known-issues#distributed-transactions-can-be-executed-after-removing-sql-managed-instance-from-server-trust-group) for details.

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Azure SQL Managed Instance Server Trust Group. Changing this forces a new resource to be created.

* `resource_group_name` - (Required) The name of the Resource Group where the Azure SQL Managed Instance Server Trust Group should exist. Changing this forces a new resource to be created.

* `location` - (Required) The Azure Region where the Azure SQL Managed Instance Server Trust Group should exist. Changing this forces a new resource to be created.

* `managed_instance_ids` - (Required) A set of Azure SQL Managed Instance IDs that are members of this Server Trust Group. A minimum of 2 Managed Instance IDs is required.

* `trust_scopes` - (Required) A set of trust scopes for this Server Trust Group. Possible values are `GlobalTransactions` and `ServiceBroker`. Changing this forces a new resource to be created.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Azure SQL Managed Instance Server Trust Group.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Azure SQL Managed Instance Server Trust Group.
* `read` - (Defaults to 5 minutes) Used when retrieving the Azure SQL Managed Instance Server Trust Group.
* `update` - (Defaults to 30 minutes) Used when updating the Azure SQL Managed Instance Server Trust Group.
* `delete` - (Defaults to 30 minutes) Used when deleting the Azure SQL Managed Instance Server Trust Group.

## Import

Azure SQL Managed Instance Server Trust Groups can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_mssql_managed_instance_server_trust_group.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/group1/providers/Microsoft.Sql/locations/westeurope/serverTrustGroups/group1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Sql` - 2025-01-01
