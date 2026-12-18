---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_kubernetes_managed_namespace"
description: |-
  Manages a Kubernetes Managed Namespace.
---

# azurerm_kubernetes_managed_namespace

Manages a Kubernetes Managed Namespace.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_kubernetes_cluster" "example" {
  name                = "example-aks"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  dns_prefix          = "exampleaks"

  default_node_pool {
    name       = "default"
    node_count = 1
    vm_size    = "Standard_DS2_v2"
  }

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_kubernetes_managed_namespace" "example" {
  name                  = "example-namespace"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.example.id
  location              = azurerm_resource_group.example.location

  resource_quota {
    cpu_request    = "1000m"
    cpu_limit      = "2000m"
    memory_request = "1Gi"
    memory_limit   = "2Gi"
  }
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Kubernetes Managed Namespace. Changing this forces a new resource to be created.

* `kubernetes_cluster_id` - (Required) The ID of the Kubernetes Cluster where this Managed Namespace should be created. Changing this forces a new resource to be created.

* `location` - (Required) The Azure Region where the Kubernetes Managed Namespace should exist. Changing this forces a new resource to be created.

* `resource_quota` - (Required) A `resource_quota` block as defined below.

* `adoption_policy` - (Optional) What happens if a Kubernetes namespace with the same name already exists in the cluster. Possible values are `Always`, `IfIdentical`, and `Never`. Defaults to `Never`.

* `annotations` - (Optional) A mapping of annotations which should be assigned to the Kubernetes Managed Namespace.

* `delete_policy` - (Optional) Whether the Kubernetes namespace is deleted or kept when the Kubernetes Managed Namespace is deleted. Possible values are `Delete` and `Keep`. Defaults to `Keep`.

 * `network_policy` - (Optional) A `network_policy` block as defined below.

---

* `tags` - (Optional) A mapping of tags which should be assigned to the Kubernetes Managed Namespace.

---

A `resource_quota` block supports the following:

* `cpu_limit` - (Required) The CPU limit for the Managed Namespace, in milliCPU form for example `2000m`.

* `cpu_request` - (Required) The CPU request for the Managed Namespace, in milliCPU form for example `1000m`.

* `memory_limit` - (Required) The memory limit for the Managed Namespace, in Power-of-two form or example `2Gi`.

* `memory_request` - (Required) The memory request for the Managed Namespace, in Power-of-two for example `1Gi`.

---

A `network_policy` block supports the following:

`egress` - (Required) The egress policy for the namespace. Possible values are `AllowAll`, `AllowSameNamespace`, and `DenyAll`. Defaults to `AllowAll`.
`ingress` - (Required) The ingress policy for the namespace. Possible values are `AllowAll`, `AllowSameNamespace`, and `DenyAll`. Defaults to `AllowSameNamespace`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Kubernetes Managed Namespace.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Kubernetes Managed Namespace.
* `read` - (Defaults to 5 minutes) Used when retrieving the Kubernetes Managed Namespace.
* `update` - (Defaults to 30 minutes) Used when updating the Kubernetes Managed Namespace.
* `delete` - (Defaults to 30 minutes) Used when deleting the Kubernetes Managed Namespace.

## Import

Kubernetes Managed Namespaces can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_kubernetes_managed_namespace.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/group1/providers/Microsoft.ContainerService/managedClusters/cluster1/managedNamespaces/namespace1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.ContainerService` - 2026-07-01
