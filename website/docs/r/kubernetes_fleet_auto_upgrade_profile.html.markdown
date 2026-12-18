---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_kubernetes_fleet_auto_upgrade_profile"
description: |-
  Manages a Kubernetes Fleet Auto Upgrade Profile.
---

# azurerm_kubernetes_fleet_auto_upgrade_profile

Manages a Kubernetes Fleet Auto Upgrade Profile. Enabled profiles can automatically start update runs against Fleet members.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_kubernetes_fleet_manager" "example" {
  name                = "example-fleet"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
}

resource "azurerm_kubernetes_fleet_auto_upgrade_profile" "example" {
  name                        = "example-profile"
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.example.id
  channel                     = "Stable"
}
```

## Arguments Reference

* `name` - (Required) The name of the auto upgrade profile. Changing this forces a new resource to be created.
* `kubernetes_fleet_manager_id` - (Required) The ID of the Kubernetes Fleet Manager. Changing this forces a new resource to be created.
* `channel` - (Required) The upgrade channel: `Stable`, `Rapid`, `NodeImage` or `TargetKubernetesVersion`.
* `disabled` - (Optional) Whether automatic upgrades are disabled. Defaults to `false`.
* `long_term_support_enabled` - (Optional) Whether long-term support versions are eligible. Defaults to `false`.
* `node_image_selection` - (Optional) The node image selection: `Latest` or `Consistent`. Defaults to `Latest`.
* `target_kubernetes_version` - (Optional) The target Kubernetes minor version. Required for `TargetKubernetesVersion` and not supported by other channels.
* `fleet_update_strategy_id` - (Optional) The ID of the Fleet Update Strategy used for generated update runs.

## Attributes Reference

* `id` - The ID of the auto upgrade profile.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the profile.
* `read` - (Defaults to 5 minutes) Used when retrieving the profile.
* `update` - (Defaults to 30 minutes) Used when updating the profile.
* `delete` - (Defaults to 30 minutes) Used when deleting the profile.

## Import

```shell
terraform import azurerm_kubernetes_fleet_auto_upgrade_profile.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.ContainerService/fleets/example-fleet/autoUpgradeProfiles/example-profile
```

## API Providers

* `Microsoft.ContainerService` - 2026-06-01
