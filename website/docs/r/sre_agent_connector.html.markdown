---
subcategory: "SRE Agents"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_sre_agent_connector"
description: |-
  Manages an SRE Agent Connector.
---

# azurerm_sre_agent_connector

Manages an SRE Agent Connector.

~> **Note:** Read and import require the `Microsoft.App/agents/connectors/listSecrets/action` permission to retrieve `data_source` and the full contents of `extended_properties_json`. The standard GET response omits `data_source` and can redact values within `extended_properties_json`.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resource-group"
  location = "West US 2"
}

resource "azurerm_user_assigned_identity" "example" {
  name                = "example-user-assigned-identity"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
}

resource "azurerm_sre_agent" "example" {
  name                = "example-sre-agent"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  identity {
    type         = "SystemAssigned, UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.example.id]
  }
}

resource "azurerm_kusto_cluster" "example" {
  name                = "example-kusto-cluster"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  sku {
    name     = "Dev(No SLA)_Standard_D11_v2"
    capacity = 1
  }
}

resource "azurerm_kusto_database" "example" {
  name                = "example-kusto-database"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
  cluster_name        = azurerm_kusto_cluster.example.name
}

resource "azurerm_kusto_database" "secondary" {
  name                = "example-kusto-database-secondary"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
  cluster_name        = azurerm_kusto_cluster.example.name
}

resource "azurerm_kusto_database_principal_assignment" "example" {
  for_each = {
    primary   = azurerm_kusto_database.example.name
    secondary = azurerm_kusto_database.secondary.name
  }

  name                = "example-kusto-database-principal-assignment"
  resource_group_name = azurerm_resource_group.example.name
  cluster_name        = azurerm_kusto_cluster.example.name
  database_name       = each.value
  principal_id        = azurerm_user_assigned_identity.example.client_id
  principal_type      = "App"
  role                = "Viewer"
  tenant_id           = azurerm_user_assigned_identity.example.tenant_id
}

resource "azurerm_sre_agent_connector" "example" {
  name                      = "example-sre-agent-connector"
  sre_agent_id              = azurerm_sre_agent.example.id
  data_connector_type       = "Kusto"
  data_source               = "${azurerm_kusto_cluster.example.uri}/${azurerm_kusto_database.example.name}"
  user_assigned_identity_id = azurerm_user_assigned_identity.example.id

  extended_properties_json = jsonencode({
    additionalClusters = [
      "${azurerm_kusto_cluster.example.uri}/${azurerm_kusto_database.secondary.name}"
    ]
  })

  depends_on = [azurerm_kusto_database_principal_assignment.example]
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the SRE Agent Connector. Must be between 2 and 32 characters, start with a letter, end with a letter or digit, and contain only letters, digits, and hyphens. Changing this forces a new resource to be created.

* `sre_agent_id` - (Required) The ID of the SRE Agent where the SRE Agent Connector should exist. Changing this forces a new resource to be created.

* `data_connector_type` - (Required) The type of data connector, such as `Kusto`. Changing this forces a new resource to be created.

* `data_source` - (Required) The connection string or endpoint of the data source. This value is sensitive.

~> **Note:** The data source format depends on `data_connector_type`. For `Kusto`, use an HTTPS cluster URI followed by the database name, as shown in the example.

* `extended_properties_json` - (Optional) A JSON-encoded object containing connector-specific properties, including nested objects and arrays. This value is sensitive.

* `user_assigned_identity_id` - (Optional) The ID of the User Assigned Managed Identity used to access the data source.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the SRE Agent Connector.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the SRE Agent Connector.
* `read` - (Defaults to 5 minutes) Used when retrieving the SRE Agent Connector.
* `update` - (Defaults to 30 minutes) Used when updating the SRE Agent Connector.
* `delete` - (Defaults to 30 minutes) Used when deleting the SRE Agent Connector.

## Import

An SRE Agent Connector can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_sre_agent_connector.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.App/agents/agent1/connectors/connector1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.App` - 2026-07-01
