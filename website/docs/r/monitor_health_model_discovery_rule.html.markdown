---
subcategory: "Monitor Health Models"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_health_model_discovery_rule"
description: |-
  Manages a Discovery Rule within an Azure Monitor Health Model.
---

# azurerm_monitor_health_model_discovery_rule

Manages a Discovery Rule within an Azure Monitor Health Model.

A Discovery Rule creates Entities in a Health Model from an Azure Resource Graph query or Application Insights topology. It can also create Relationships between those Entities.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "North Europe"
}

resource "azurerm_storage_account" "example" {
  name                     = "examplediscoveryacct"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_monitor_health_model" "example" {
  name                = "example-health-model"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "example" {
  scope                = azurerm_storage_account.example.id
  role_definition_name = "Reader"
  principal_id         = azurerm_monitor_health_model.example.identity[0].principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_monitor_health_model_authentication_setting" "example" {
  name             = "example-authentication-setting"
  health_model_id  = azurerm_monitor_health_model.example.id
  managed_identity = "SystemAssigned"

  depends_on = [azurerm_role_assignment.example]
}

resource "azurerm_monitor_health_model_discovery_rule" "example" {
  name                        = "discover-workload-resources"
  health_model_id             = azurerm_monitor_health_model.example.id
  display_name                = "Discover workload resources"
  authentication_setting_name = azurerm_monitor_health_model_authentication_setting.example.name

  resource_graph_query = "resources | where id =~ '${azurerm_storage_account.example.id}' | project id"

  relationship_discovery_enabled = true
  recommended_signals_enabled    = true
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of this Discovery Rule. The name must have 3 to 260 characters. It must start and end with a letter or a number, and it can contain only letters, numbers, and hyphens. Changing this forces a new resource to be created.

* `health_model_id` - (Required) The ID of the Health Model that contains this Discovery Rule. Changing this forces a new resource to be created.

* `authentication_setting_name` - (Required) The name of the `azurerm_monitor_health_model_authentication_setting` that runs the discovery query. The Discovery Rule assigns this Authentication Setting to each discovered Entity.

* `resource_graph_query` - (Optional) The Azure Resource Graph KQL query that discovers resources. The query must have 1 to 5000 characters. It must project a column named `id` that contains the resource ID. You must specify either `resource_graph_query` or `application_insights_id`, but not both. Changing this forces a new resource to be created.

* `application_insights_id` - (Optional) The ID of the Application Insights component whose topology discovers resources. You must specify either `resource_graph_query` or `application_insights_id`, but not both. Changing this forces a new resource to be created.

* `display_name` - (Optional) The display name of this Discovery Rule. The display name must have 1 to 260 characters.

* `relationship_discovery_enabled` - (Optional) Whether Azure creates Relationships between discovered Entities automatically with built-in rules. Defaults to `true`.

~> **Note:** You cannot delete a Relationship that a Discovery Rule created.

* `recommended_signals_enabled` - (Optional) Whether Azure adds all recommended signals to discovered Entities. Defaults to `true`.

* `resource_health_signal_enabled` - (Optional) Whether Azure adds a signal from the Azure Resource Health availability state of each discovered resource. Defaults to `true`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Discovery Rule.

* `entity_name` - The name of the Entity that represents this Discovery Rule. This Entity can take a few minutes to appear after Azure creates the Discovery Rule.

* `discovery_error` - The execution error message that Azure reports for this Discovery Rule. Discovery runs asynchronously and can report an error after the rule finishes provisioning.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Discovery Rule.
* `read` - (Defaults to 5 minutes) Used when retrieving the Discovery Rule.
* `update` - (Defaults to 30 minutes) Used when updating the Discovery Rule.
* `delete` - (Defaults to 30 minutes) Used when deleting the Discovery Rule.

## Import

Health Model Discovery Rules can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_monitor_health_model_discovery_rule.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.CloudHealth/healthmodels/model1/discoveryrules/rule1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CloudHealth` - 2026-11-01
