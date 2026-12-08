---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_job_private_endpoint"
description: |-
  Manages an Elastic Job Private Endpoint.
---

# azurerm_mssql_job_private_endpoint

Manages an Elastic Job Private Endpoint.

~> **Note:** After an Elastic Job Private Endpoint is created, the resulting private endpoint connection starts in a `Pending` state and must be approved on the target SQL Server before the Elastic Job Agent can communicate over it. Due to an Azure SQL service limitation, only one unapproved Elastic Job Private Endpoint can be pending per Elastic Job Agent at a time; creating another private endpoint on the same agent before the previous one is approved returns `409 ElasticJobAgentIsBusy`.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resource-group"
  location = "West Europe"
}

resource "azurerm_mssql_server" "example" {
  name                         = "example-server"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  version                      = "12.0"
  administrator_login          = "4dm1n157r470r"
  administrator_login_password = "4-v3ry-53cr37-p455w0rd"
}

resource "azurerm_mssql_database" "example" {
  name      = "example-db"
  server_id = azurerm_mssql_server.example.id
  collation = "SQL_Latin1_General_CP1_CI_AS"
  sku_name  = "S1"
}

resource "azurerm_mssql_job_agent" "example" {
  name        = "example-job-agent"
  location    = azurerm_resource_group.example.location
  database_id = azurerm_mssql_database.example.id
}

resource "azurerm_mssql_server" "target" {
  name                         = "example-target-server"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  version                      = "12.0"
  administrator_login          = "4dm1n157r470r"
  administrator_login_password = "4-v3ry-53cr37-p455w0rd"
}

resource "azurerm_mssql_job_private_endpoint" "example" {
  name             = "example-job-private-endpoint"
  job_agent_id     = azurerm_mssql_job_agent.example.id
  target_server_id = azurerm_mssql_server.target.id
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Elastic Job Private Endpoint. Changing this forces a new Elastic Job Private Endpoint to be created.

* `job_agent_id` - (Required) The ID of the Elastic Job Agent. Changing this forces a new Elastic Job Private Endpoint to be created.

* `target_server_id` - (Required) The ID of the target MS SQL Server that this Elastic Job Private Endpoint connects to. Changing this forces a new Elastic Job Private Endpoint to be created.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Elastic Job Private Endpoint.

* `private_endpoint_id` - The service-managed Private Endpoint identifier created for this Elastic Job Private Endpoint.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Elastic Job Private Endpoint.
* `read` - (Defaults to 5 minutes) Used when retrieving the Elastic Job Private Endpoint.
* `delete` - (Defaults to 30 minutes) Used when deleting the Elastic Job Private Endpoint.

## Import

Elastic Job Private Endpoints can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_mssql_job_private_endpoint.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/mygroup1/providers/Microsoft.Sql/servers/myserver1/jobAgents/myjobagent1/privateEndpoints/myprivateendpoint1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Sql` - 2025-01-01
