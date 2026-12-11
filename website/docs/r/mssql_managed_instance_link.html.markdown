---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_managed_instance_link"
description: |-
  Manages a Managed Instance Link (Distributed Availability Group) between a SQL Server and an Azure SQL Managed Instance.
---

# azurerm_mssql_managed_instance_link

Manages a Managed Instance Link (Distributed Availability Group) between a SQL Server and an Azure SQL Managed Instance.

~> **Note:** Before creating this resource, the SQL Server side must be prepared: an availability group containing the databases to replicate, a database mirroring endpoint that the Managed Instance can reach, and a certificate trust between SQL Server and the Managed Instance. See [Prepare your environment for a link](https://learn.microsoft.com/azure/azure-sql/managed-instance/managed-instance-link-preparation) for more information.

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
  address_prefixes     = ["10.0.2.0/24"]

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

resource "azurerm_mssql_managed_instance" "example" {
  name                = "example-managed-instance"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  license_type       = "BasePrice"
  sku_name           = "GP_Gen5"
  storage_size_in_gb = 32
  subnet_id          = azurerm_subnet.example.id
  vcores             = 4

  administrator_login          = "msadministrator"
  administrator_login_password = "thisIsDog11"
}

resource "azurerm_mssql_managed_instance_link" "example" {
  name                             = "example-link"
  managed_instance_id              = azurerm_mssql_managed_instance.example.id
  database_names                   = ["exampledb"]
  instance_availability_group_name = "example-mi-ag"
  partner_availability_group_name  = "example-sqlserver-ag"
  partner_endpoint                 = "TCP://sqlserver.example.com:5022"
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Managed Instance Link. Changing this forces a new resource to be created.

* `managed_instance_id` - (Required) The ID of the Azure SQL Managed Instance on which the Managed Instance Link should exist. Changing this forces a new resource to be created.

* `database_names` - (Required) A list of database names to replicate in the Managed Instance Link. Changing this forces a new resource to be created.

-> **Note:** When `instance_link_role` is `Primary`, you can reference the `name` attribute of an `azurerm_mssql_managed_database` resource here.

* `instance_availability_group_name` - (Required) The name of the availability group on the Managed Instance side. Changing this forces a new resource to be created.

* `partner_availability_group_name` - (Required) The name of the availability group on the SQL Server side. Changing this forces a new resource to be created.

* `partner_endpoint` - (Required) The SQL Server side database mirroring endpoint URL, such as `TCP://SERVER:7022`. Changing this forces a new resource to be created.

* `failover_mode` - (Optional) The link failover mode. Possible values are `Manual` and `None`. Defaults to `None`. Changing this forces a new resource to be created.

-> **Note:** `Manual` is intended to be used for two-way failover with a supported SQL Server, `None` for one-way failover to Azure.

* `instance_link_role` - (Optional) The link role of the Managed Instance side. Possible values are `Primary` and `Secondary`. Defaults to `Secondary`. Changing this forces a new resource to be created.

~> **Note:** Failing over the link outside of Terraform changes the role reported for the Managed Instance side, which will cause Terraform to plan a replacement of this resource unless `instance_link_role` is updated to match, or ignored using `lifecycle.ignore_changes`.

* `replication_mode` - (Optional) The replication mode of the link. Possible values are `Async` and `Sync`. Defaults to `Async`.

* `seeding_mode` - (Optional) The database seeding mode. Possible values are `Automatic` and `Manual`. Defaults to `Automatic`. Changing this forces a new resource to be created.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Managed Instance Link.

* `partner_link_role` - The link role of the SQL Server side.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 hour) Used when creating the Managed Instance Link.
* `read` - (Defaults to 5 minutes) Used when retrieving the Managed Instance Link.
* `update` - (Defaults to 1 hour) Used when updating the Managed Instance Link.
* `delete` - (Defaults to 1 hour) Used when deleting the Managed Instance Link.

## Import

Managed Instance Links can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_mssql_managed_instance_link.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resGroup1/providers/Microsoft.Sql/managedInstances/managedInstance1/distributedAvailabilityGroups/link1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Sql` - 2025-01-01
