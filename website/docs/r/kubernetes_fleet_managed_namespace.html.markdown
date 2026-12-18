---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_kubernetes_fleet_managed_namespace"
description: |-
  Manages a Kubernetes Fleet Managed Namespace.
---

# azurerm_kubernetes_fleet_managed_namespace

Manages a namespace across member clusters of an existing Kubernetes Fleet Manager with a hub cluster. The Fleet Manager resource's deprecated `hub_profile` cannot provision a hub; use an existing Fleet with a hub.

~> **Note:** By default, the namespace is propagated to every joined member cluster. Use placement selectors or member names to restrict its scope.

~> **Warning:** `delete_policy = "Delete"` deletes the Kubernetes namespace and everything in it from member clusters when the managed namespace is deleted, including namespaces adopted by the Fleet.

## Example Usage

```hcl
data "azurerm_kubernetes_fleet_manager" "example" {
  name                = "example-fleet"
  resource_group_name = "example-resources"
}

resource "azurerm_kubernetes_fleet_managed_namespace" "example" {
  name                        = "example"
  kubernetes_fleet_manager_id = data.azurerm_kubernetes_fleet_manager.example.id
  location                    = data.azurerm_kubernetes_fleet_manager.example.location
  adoption_policy             = "Never"
  delete_policy               = "Keep"
  labels                      = { team = "platform" }
}
```

## Arguments Reference

* `name` - (Required) The namespace name. Changing this forces a new resource.
* `kubernetes_fleet_manager_id` - (Required) The Fleet Manager ID. Changing this forces a new resource.
* `location` - (Required) The Azure region. Changing this forces a new resource.
* `adoption_policy` - (Required) How existing namespaces are adopted: `Never`, `IfIdentical` or `Always`.
* `delete_policy` - (Required) Whether managed namespaces and their contents are retained (`Keep`) or deleted (`Delete`).
* `labels` - (Optional) Kubernetes namespace labels.
* `annotations` - (Optional) Kubernetes namespace annotations.
* `tags` - (Optional) Azure resource tags.
* `default_network_policy` - (Optional) A block containing `ingress` and `egress`, each of which can be `AllowAll`, `AllowSameNamespace` or `DenyAll`.
* `default_resource_quota` - (Optional) A block containing `cpu_limit`, `cpu_request`, `memory_limit` and `memory_request` Kubernetes quantity strings.
* `placement_type` - (Optional) The placement type, `PickAll` or `PickFixed`. Defaults to `PickAll`, which selects all joined clusters unless selectors are supplied.
* `placement_cluster_names` - (Optional) Fleet member names. Requires `placement_type` to be `PickFixed` and cannot be combined with `placement_selector`. An empty list selects no members.
* `placement_selector` - (Optional) One or more selector terms, valid with `placement_type` set to `PickAll`. Each supports `match_labels`, `label_match_expression` and `property_match_expression`.
* `placement_toleration` - (Optional) One or more blocks with `key`, `operator`, `value` and `effect`.

Each `label_match_expression` supports `key`, `operator` (`In`, `NotIn`, `Exists` or `DoesNotExist`) and `values`. Each `property_match_expression` supports `name`, `operator` (`Eq`, `Ne`, `Gt`, `Ge`, `Lt` or `Le`) and `values`.

## Attributes Reference

* `id` - The ID of the managed namespace.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the namespace.
* `read` - (Defaults to 5 minutes) Used when retrieving the namespace.
* `update` - (Defaults to 30 minutes) Used when updating the namespace.
* `delete` - (Defaults to 30 minutes) Used when deleting the namespace.

## Import

```shell
terraform import azurerm_kubernetes_fleet_managed_namespace.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.ContainerService/fleets/example-fleet/managedNamespaces/example
```

## API Providers

* `Microsoft.ContainerService` - 2026-06-01
