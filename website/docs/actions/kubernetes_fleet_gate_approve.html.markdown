---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_kubernetes_fleet_gate_approve"
description: |-
  Approves a pending Kubernetes Fleet rollout gate.
---

# azurerm_kubernetes_fleet_gate_approve

Approves an existing pending approval gate, allowing the update run to proceed. Gates are created by the Fleet service when an update run executes; use the `azurerm_kubernetes_fleet_gates` data source to discover their IDs and states.

The action requires Azure to return an ETag and uses it to protect against concurrent changes.

## Example Usage

```hcl
action "azurerm_kubernetes_fleet_gate_approve" "example" {
  config {
    gate_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example/providers/Microsoft.ContainerService/fleets/example/gates/example"
  }
}
```

## Arguments Reference

* `gate_id` - (Required) The ID of the pending Fleet approval gate.

## API Providers

* `Microsoft.ContainerService` - 2026-06-01
