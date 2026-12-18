---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_kubernetes_fleet_auto_upgrade_profile"
description: |-
  Lists Kubernetes Fleet Auto Upgrade Profiles.
---

# List resource: azurerm_kubernetes_fleet_auto_upgrade_profile

Lists auto upgrade profiles in a Kubernetes Fleet Manager.

## Example Usage

```hcl
list "azurerm_kubernetes_fleet_auto_upgrade_profile" "example" {
  provider = azurerm
  config {
    kubernetes_fleet_manager_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example/providers/Microsoft.ContainerService/fleets/example"
  }
}
```

## Argument Reference

* `kubernetes_fleet_manager_id` - (Required) The ID of the Fleet Manager to query.
