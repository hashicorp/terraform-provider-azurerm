---
subcategory: "Monitor Health Models"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_health_model_relationship"
description: |-
  Manages a Relationship between two Entities within an Azure Monitor Health Model.
---

# azurerm_monitor_health_model_relationship

Manages a Relationship between two Entities within an Azure Monitor Health Model.

A Relationship connects two Entities in the health graph. The parent Entity calculates its health state from the health state of the child Entity based on the settings in the `dependency` block.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "North Europe"
}

resource "azurerm_monitor_health_model" "example" {
  name                = "example-health-model"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  identity {
    type = "SystemAssigned"
  }
}

# Each Health Model has a root Entity. Use root_entity_name to refer to it.
resource "azurerm_monitor_health_model_entity" "data_tier" {
  name            = "example-data-tier"
  health_model_id = azurerm_monitor_health_model.example.id
  display_name    = "Data Tier"

  signal_group {
    dependency {
      aggregation_type = "WorstOf"
    }
  }
}

resource "azurerm_monitor_health_model_relationship" "example" {
  name               = "r-workload-data-tier"
  health_model_id    = azurerm_monitor_health_model.example.id
  parent_entity_name = azurerm_monitor_health_model.example.root_entity_name
  child_entity_name  = azurerm_monitor_health_model_entity.data_tier.name
  display_name       = "Workload depends on Data Tier"
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of this Relationship. The name must have 3 to 260 characters. It must start and end with a letter or a number, and it can contain only letters, numbers, and hyphens. Changing this forces a new resource to be created.

-> **Note:** Use a fixed name (for example, `r-<parent>-<child>`) instead of a generated GUID. This keeps the Relationship name the same between runs.

* `health_model_id` - (Required) The ID of the Health Model that contains this Relationship. Changing this forces a new resource to be created.

* `parent_entity_name` - (Required) The name of the parent Entity. Changing this forces a new resource to be created.

* `child_entity_name` - (Required) The name of the child Entity. Changing this forces a new resource to be created.

~> **Note:** You can connect a parent Entity and a child Entity with only one Relationship.

* `display_name` - (Optional) The display name of this Relationship. The display name must have 1 to 260 characters.

* `tags` - (Optional) A mapping of tags to assign to this Relationship.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Relationship.

* `discovered_by` - The name of the `azurerm_monitor_health_model_discovery_rule` that discovered this Relationship. You cannot delete a Relationship that a Discovery Rule discovered.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Relationship.
* `read` - (Defaults to 5 minutes) Used when retrieving the Relationship.
* `update` - (Defaults to 30 minutes) Used when updating the Relationship.
* `delete` - (Defaults to 30 minutes) Used when deleting the Relationship.

## Import

Health Model Relationships can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_monitor_health_model_relationship.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.CloudHealth/healthmodels/model1/relationships/relationship1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CloudHealth` - 2026-11-01
