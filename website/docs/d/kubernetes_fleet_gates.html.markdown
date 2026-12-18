---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: Data Source: azurerm_kubernetes_fleet_gates"
description: |-
  Lists the gates of a Kubernetes Fleet Manager.
---

# Data Source: azurerm_kubernetes_fleet_gates

Use this data source to list the gates of a Kubernetes Fleet Manager. Gates are created by Azure as update runs execute.

## Example Usage

```hcl
data "azurerm_kubernetes_fleet_manager" "example" {
  name                = "example"
  resource_group_name = "example-resource-group"
}

data "azurerm_kubernetes_fleet_gates" "example" {
  kubernetes_fleet_manager_id = data.azurerm_kubernetes_fleet_manager.example.id
}

output "gate_ids" {
  value = [for gate in data.azurerm_kubernetes_fleet_gates.example.gates : gate.id]
}
```

## Arguments Reference

The following arguments are supported:

* `kubernetes_fleet_manager_id` - (Required) The ID of the Kubernetes Fleet Manager.

* `filter` - (Optional) A filter expression passed to the Azure Fleet gates API.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Kubernetes Fleet Manager.

* `gates` - A list of gates sorted by ID. All pages of matching gates are retrieved. Each gate exports:

  * `id` - The ID of the gate. This can be used with the `azurerm_kubernetes_fleet_gate_approve` action.
  * `name` - The name of the gate.
  * `resource_type` - The Azure resource type of the gate.
  * `etag` - The entity tag of the gate.
  * `display_name` - The display name of the gate.
  * `gate_type` - The type of the gate.
  * `state` - The state of the gate.
  * `provisioning_state` - The provisioning state of the gate.
  * `target_id` - The ID of the resource controlled by the gate.
  * `update_run_name` - The name of the target update run.
  * `stage` - The target update stage, if applicable.
  * `group` - The target update group, if applicable.
  * `timing` - Whether the gate is before or after its target.
  * `created_at` - The time the gate was created.
  * `created_by` - The identity that created the gate.
  * `created_by_type` - The type of identity that created the gate.
  * `last_modified_at` - The time the gate was last modified.
  * `last_modified_by` - The identity that last modified the gate.
  * `last_modified_by_type` - The type of identity that last modified the gate.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `read` - (Defaults to 5 minutes) Used when listing gates.

## API Providers

This data source uses the following Azure API Providers:

* `Microsoft.ContainerService` - 2026-06-01
