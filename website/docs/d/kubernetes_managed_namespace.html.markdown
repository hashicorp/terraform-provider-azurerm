---
subcategory: "Container"
layout: "azurerm"
page_title: "Azure Resource Manager: Data Source: azurerm_kubernetes_managed_namespace"
description: |-
  Gets information about an existing Kubernetes Managed Namespace.
---

# Data Source: azurerm_kubernetes_managed_namespace

Use this data source to access information about an existing Kubernetes Managed Namespace.

## Example Usage

```hcl
data "azurerm_kubernetes_cluster" "example" {
  name                = "example-cluster"
  resource_group_name = "example-resources"
}

data "azurerm_kubernetes_managed_namespace" "example" {
  name                  = "example-namespace"
  kubernetes_cluster_id = data.azurerm_kubernetes_cluster.example.id
}

output "id" {
  value = data.azurerm_kubernetes_managed_namespace.example.id
}
```

## Arguments Reference

The following arguments are supported:

* `kubernetes_cluster_id` - (Required) The ID of the Kubernetes Cluster where the Kubernetes Managed Namespace exists.

* `name` - (Required) The name of this Kubernetes Managed Namespace.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Kubernetes Managed Namespace.

* `adoption_policy` - What happens if a Kubernetes namespace with the same name already exists in the cluster.

* `annotations` - A mapping of annotations assigned to the Kubernetes Managed Namespace.

* `delete_policy` - Whether the Kubernetes namespace is deleted or kept when the Kubernetes Managed Namespace is deleted.

* `location` - The Azure Region where the Kubernetes Managed Namespace exists.

* `network_policy` - A `network_policy` block as defined below.

* `resource_quota` - A `resource_quota` block as defined below.

* `tags` - A mapping of tags assigned to the Kubernetes Managed Namespace.

---

A `network_policy` block exports the following:

* `egress` - The egress policy for the namespace.

* `ingress` - The ingress policy for the namespace.

---

A `resource_quota` block exports the following:

* `cpu_limit` - The CPU limit of the Managed Namespace.

* `cpu_request` - The CPU request of the Managed Namespace.

* `memory_limit` - The memory limit of the Managed Namespace.

* `memory_request` - The memory request of the Managed Namespace.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `read` - (Defaults to 5 minutes) Used when retrieving the Kubernetes Managed Namespace.

## API Providers
<!-- This section is generated, changes will be overwritten -->
This data source uses the following Azure API Providers:

* `Microsoft.ContainerService` - 2026-07-01
