---
subcategory: "Monitor Health Models"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_health_model_signal_definition"
description: |-
  Manages a Signal Definition within an Azure Monitor Health Model.
---

# azurerm_monitor_health_model_signal_definition

Manages a Signal Definition within an Azure Monitor Health Model.

A Signal Definition is a reusable signal template. An Entity can use it through `signal_definition_name` instead of repeating the same metric, query, and threshold settings inline.

An Entity signal that uses a Signal Definition can override its metric, query, evaluation rule, and refresh interval. Any setting not overridden by the signal is inherited from the Signal Definition. The Signal Definition still requires its kind-specific block and `evaluation_rule`.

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

resource "azurerm_monitor_health_model_signal_definition" "example" {
  name             = "storage-availability"
  health_model_id  = azurerm_monitor_health_model.example.id
  display_name     = "Storage Account Availability"
  refresh_interval = "PT5M"
  data_unit        = "Percent"

  azure_resource_metric {
    metric_namespace = "Microsoft.Storage/storageAccounts"
    metric_name      = "Availability"
    aggregation_type = "Average"
    time_grain       = "PT5M"
  }

  evaluation_rule {
    degraded {
      operator  = "LessThan"
      threshold = 99.9
    }

    unhealthy {
      operator  = "LessThan"
      threshold = 99
    }
  }
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of this Signal Definition. The name must have 3 to 260 characters. It must start and end with a letter or a number, and it can contain only letters, numbers, and hyphens. Changing this forces a new resource to be created.

* `health_model_id` - (Required) The ID of the Health Model that contains this Signal Definition. Changing this forces a new resource to be created.

* `evaluation_rule` - (Required) An `evaluation_rule` block as defined below.

* `azure_resource_metric` - (Optional) An `azure_resource_metric` block as defined below. You must specify one of `azure_resource_metric`, `log_analytics_query`, or `prometheus_metrics_query`. Changing this forces a new resource to be created.

* `log_analytics_query` - (Optional) A `log_analytics_query` block as defined below. You must specify one of `azure_resource_metric`, `log_analytics_query`, or `prometheus_metrics_query`. Changing this forces a new resource to be created.

* `prometheus_metrics_query` - (Optional) A `prometheus_metrics_query` block as defined below. You must specify one of `azure_resource_metric`, `log_analytics_query`, or `prometheus_metrics_query`. Changing this forces a new resource to be created.

* `display_name` - (Optional) The display name of this Signal Definition. The display name must have 1 to 260 characters.

* `refresh_interval` - (Optional) How often Azure evaluates the signal. Possible values are `PT1M`, `PT5M`, `PT10M`, `PT15M`, `PT30M`, `PT1H` and `PT2H`. Defaults to `PT1M`.

* `data_unit` - (Optional) The unit of the signal result (for example, `Percent`, `Count`, `Bytes`, or `MilliSeconds`). The value must have 1 to 100 characters.

* `tags` - (Optional) A mapping of tags to assign to this Signal Definition.

---

An `azure_resource_metric` block supports the following:

* `metric_namespace` - (Required) The Azure Monitor metric namespace (for example, `Microsoft.Storage/storageAccounts`). The value must have 1 to 256 characters.

* `metric_name` - (Required) The Azure Monitor metric name. The value must have 1 to 256 characters.

* `aggregation_type` - (Required) The aggregation that Azure applies to the metric. Possible values are `None`, `Average`, `Count`, `Minimum`, `Maximum` and `Total`.

* `time_grain` - (Required) The time range over which Azure evaluates the signal, as an ISO 8601 duration (for example, `PT5M`). The value must have 1 to 100 characters.

~> **Note:** The target metric must support `time_grain`, and `refresh_interval` must be less than or equal to `time_grain`. Terraform cannot check these constraints at plan time. Azure rejects invalid values on apply.

* `dimension_filter` - (Optional) A filter that Azure applies to the dimensions of the metric (for example, `ResponseType eq 'ServerBusyError'`). The value must have 1 to 2048 characters.

---

A `log_analytics_query` block supports the following:

* `query_text` - (Required) The KQL query that Azure evaluates. The query must have 1 to 5000 characters.

* `time_grain` - (Optional) The time range over which Azure evaluates the signal, as an ISO 8601 duration. The value must have 1 to 100 characters. If you omit this argument, the KQL query must define its own time range.

* `value_column_name` - (Optional) The numeric column in the query result that Azure compares against the thresholds. The value must have 1 to 100 characters. Defaults to the first column.

---

A `prometheus_metrics_query` block supports the following:

* `query_text` - (Required) The PromQL query that Azure evaluates. The query must have 1 to 5000 characters.

* `time_grain` - (Optional) The time range over which Azure evaluates the signal, as an ISO 8601 duration. The value must have 1 to 100 characters.

---

An `evaluation_rule` block supports the following:

* `unhealthy` - (Required) An `unhealthy` block as defined below.

* `degraded` - (Optional) A `degraded` block as defined below.

---

An `unhealthy` or `degraded` block supports the following:

* `operator` - (Required) How Azure compares the signal value with the threshold. Possible values are `Equal`, `GreaterThan`, `GreaterThanOrEqual`, `LessThan`, `LessThanOrEqual`, `NotEqual` and `Dynamic`.

* `threshold` - (Optional) The threshold that Azure compares the signal value against. You must set this argument for static operators, and `0` is valid. Do not set it when `operator` is `Dynamic`.

* `sensitivity` - (Optional) The sensitivity of dynamic threshold detection. Possible values are `Low`, `Medium` and `High`. You can set this argument only when `operator` is `Dynamic`.

~> **Note:** `Dynamic` is valid only on the `unhealthy` rule.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Signal Definition.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Signal Definition.
* `read` - (Defaults to 5 minutes) Used when retrieving the Signal Definition.
* `update` - (Defaults to 30 minutes) Used when updating the Signal Definition.
* `delete` - (Defaults to 30 minutes) Used when deleting the Signal Definition.

## Import

Health Model Signal Definitions can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_monitor_health_model_signal_definition.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.CloudHealth/healthmodels/model1/signaldefinitions/definition1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CloudHealth` - 2026-11-01
