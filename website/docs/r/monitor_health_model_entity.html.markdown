---
subcategory: "Monitor Health Models"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_health_model_entity"
description: |-
  Manages an Entity within an Azure Monitor Health Model.
---

# azurerm_monitor_health_model_entity

Manages an Entity within an Azure Monitor Health Model.

An Entity is a node in a Health Model. An Entity calculates its health from signals on an Azure resource, a Log Analytics Workspace, or an Azure Monitor Workspace. It can also calculate its health from its child Entities.

~> **Note:** Each Health Model has a root Entity that Azure creates automatically. To manage it, create a resource block of type `azurerm_monitor_health_model_entity` and set its `name` to `azurerm_monitor_health_model.<name>.root_entity_name`. Terraform adopts the root Entity automatically on "create". Except if the root Entity was already changed outside Terraform. Then import it first. If you destroy the root Entity resource while the Health Model still exists, Terraform resets the root Entity to its defaults in Azure instead of deleting it. 

Use `azurerm_monitor_health_model.<name>.root_entity_name` in Relationships. They will stay intact even if you remove the root Entity resource.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "North Europe"
}

resource "azurerm_storage_account" "example" {
  name                     = "examplestorageacc"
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
  scope                            = azurerm_storage_account.example.id
  role_definition_name             = "Reader"
  principal_id                     = azurerm_monitor_health_model.example.identity[0].principal_id
  skip_service_principal_aad_check = true
}

resource "azurerm_monitor_health_model_authentication_setting" "example" {
  name             = "example-authentication-setting"
  health_model_id  = azurerm_monitor_health_model.example.id
  managed_identity = "SystemAssigned"
}

resource "azurerm_monitor_health_model_entity" "example" {
  name                        = "example-storage-account"
  health_model_id             = azurerm_monitor_health_model.example.id
  display_name                = "Storage Account"
  health_objective_percentage = 99.9

  canvas_position {
    x = 120
    y = 480
  }

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.example.name
      target_resource_id          = azurerm_storage_account.example.id
      resource_health_enabled     = true

      signal {
        name             = "availability"
        display_name     = "Availability"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Availability"
        aggregation_type = "Average"
        time_grain       = "PT5M"
        refresh_interval = "PT5M"
        data_unit        = "Percent"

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
    }
  }

  signal_aggregation_group {
    name    = "storage-availability"
    members = ["availability"]
  }

  depends_on = [azurerm_role_assignment.example]
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of this Entity. The name must have 3 to 260 characters. It must start and end with a letter or a number, and it can contain only letters, numbers, and hyphens. Changing this forces a new resource to be created.

* `health_model_id` - (Required) The ID of the Health Model that contains this Entity. Changing this forces a new resource to be created.

* `display_name` - (Optional) The display name of this Entity. The display name must have 1 to 260 characters.

* `health_objective_percentage` - (Optional) The percentage of time that this Entity is expected to be healthy. Possible values range between `0` and `100`.

* `impact` - (Optional) How the health state of this Entity propagates to its parents. Possible values are `Standard`, `Limited` and `Suppressed`. Defaults to `Standard`.

* `canvas_position` - (Optional) A `canvas_position` block as defined below.

-> **Note:** Without `canvas_position`, the Azure portal stacks every Entity in one vertical column.

* `icon` - (Optional) An `icon` block as defined below.

* `signal_group` - (Optional) A `signal_group` block as defined below.

* `signal_aggregation_group` - (Optional) Up to 20 `signal_aggregation_group` blocks as defined below. Omit this argument to keep existing groups. Set `signal_aggregation_group = []` to remove all groups.

* `alert` - (Optional) An `alert` block as defined below.

* `tags` - (Optional) A mapping of tags to assign to this Entity.

---

A `canvas_position` block supports the following:

* `x` - (Required) The X coordinate of this Entity on the canvas.

* `y` - (Required) The Y coordinate of this Entity on the canvas.

---

An `icon` block supports the following:

* `name` - (Required) The name of the built-in icon, or `Custom` to use `custom_data_base64`. The name must have 1 to 100 characters.

* `custom_data_base64` - (Optional) Base64 encoded SVG data for the icon. This value overrides the built-in icon. The encoded value must have 1 to 5000 characters.

---

A `signal_group` block supports the following:

You must configure at least one child block. You can configure multiple data sources together.

* `azure_resource` - (Optional) An `azure_resource` block as defined below.

* `azure_log_analytics` - (Optional) An `azure_log_analytics` block as defined below.

* `azure_monitor_workspace` - (Optional) An `azure_monitor_workspace` block as defined below.

* `dependency` - (Optional) A `dependency` block as defined below.

---

A `signal_aggregation_group` block supports the following:

* `name` - (Required) A name that is unique in this Entity. The name must have 3 to 260 characters. It must start and end with a letter or a number, and it can contain only letters, numbers, and hyphens.

* `members` - (Required) A set of 1 to 50 signal names to aggregate. A signal can belong to multiple groups. Azure treats a name that does not resolve to a signal as `Unknown`.

* `aggregation_type` - (Optional) How this group aggregates the health states of its members. Possible values are `WorstOf`, `BestOf`, `MinHealthy`, and `MaxNotHealthy`. Defaults to `WorstOf`.

* `display_name` - (Optional) The display name of this group. The display name must have 1 to 260 characters.

* `unit` - (Optional) The threshold unit, either `Absolute` or `Percentage`. You must set this argument for `MinHealthy` and `MaxNotHealthy`.

* `unhealthy_threshold` - (Optional) The threshold at which this group becomes unhealthy. You must set this argument for `MinHealthy` and `MaxNotHealthy`.

* `degraded_threshold` - (Optional) A `degraded_threshold` block as defined below. If you omit this block, the group transitions directly between healthy and unhealthy.

* `ignore_unknown_enabled` - (Optional) Whether counting aggregations exclude signals that report `Unknown`. Defaults to `true`.

You can set `unit`, `unhealthy_threshold`, and `degraded_threshold` only for `MinHealthy` and `MaxNotHealthy`.

---

A `degraded_threshold` block supports the following:

* `value` - (Required) The threshold at which this group becomes degraded. The value must be `0` or greater. A `value` of `0` sets a degraded threshold of zero, so omit this block to set no degraded threshold.

---

An `azure_resource` block supports the following:

* `authentication_setting_name` - (Required) The name of the `azurerm_monitor_health_model_authentication_setting` that queries this data source.

* `target_resource_id` - (Required) The ID of the Azure resource that this Entity represents.

* `resource_health_enabled` - (Optional) Whether Azure adds a signal from the Azure Resource Health availability state of this resource automatically. Defaults to `true`.

* `signal` - (Optional) One or more `signal` blocks as defined below. You can assign up to 50 signals.

---

A `signal` block within `azure_resource` supports the following:

When you set `signal_definition_name`, metric fields and `evaluation_rule` are optional overrides. Without it, you must set `metric_namespace`, `metric_name`, `aggregation_type`, `time_grain`, and `evaluation_rule`.

* `name` - (Required) The name of this signal, unique in the Entity.

* `metric_namespace` - (Optional) The Azure Monitor metric namespace (for example, `Microsoft.Storage/storageAccounts`). You must set this argument if you omit `signal_definition_name`. The value must have 1 to 256 characters.

* `metric_name` - (Optional) The Azure Monitor metric name. You must set this argument if you omit `signal_definition_name`. The value must have 1 to 256 characters.

* `aggregation_type` - (Optional) The aggregation that Azure applies to the metric. You must set this argument if you omit `signal_definition_name`. Possible values are `None`, `Average`, `Count`, `Minimum`, `Maximum` and `Total`.

* `time_grain` - (Optional) The time range over which Azure evaluates the signal, as an ISO 8601 duration (for example, `PT5M`). You must set this argument if you omit `signal_definition_name`. The value must have 1 to 100 characters.

~> **Note:** The target metric must support `time_grain`, and `refresh_interval` must be less than or equal to `time_grain`. Terraform cannot check these constraints at plan time. Azure rejects invalid values on apply.

* `evaluation_rule` - (Optional) An `evaluation_rule` block as defined below. You must set this argument if you omit `signal_definition_name`.

* `display_name` - (Optional) The display name of this signal. The display name must have 1 to 260 characters.

* `dimension_filter` - (Optional) A filter that Azure applies to the dimensions of the metric (for example, `ResponseType eq 'ServerBusyError'`). The value must have 1 to 2048 characters.

* `refresh_interval` - (Optional) How often Azure evaluates the signal. Possible values are `PT1M`, `PT5M`, `PT10M`, `PT15M`, `PT30M`, `PT1H` and `PT2H`. When omitted on a signal that uses `signal_definition_name`, it inherits the interval from that Signal Definition. Otherwise it defaults to `PT1M`.

* `data_unit` - (Optional) The unit of the signal result (for example, `Percent`, `Count`, `Bytes`, or `MilliSeconds`). The value must have 1 to 100 characters.

* `signal_definition_name` - (Optional) The name of an `azurerm_monitor_health_model_signal_definition` that supplies defaults for omitted overrides. You must still set the signal name, the data source of its group, and the Authentication Setting.

---

An `azure_log_analytics` block supports the following:

* `authentication_setting_name` - (Required) The name of the `azurerm_monitor_health_model_authentication_setting` that queries this data source.

* `log_analytics_workspace_id` - (Required) The ID of the Log Analytics Workspace to query.

* `signal` - (Optional) One or more `signal` blocks as defined below. You can assign up to 50 signals.

---

A `signal` block within `azure_log_analytics` supports the following:

When you set `signal_definition_name`, query fields and `evaluation_rule` are optional overrides. Without it, you must set `query_text` and `evaluation_rule`.

* `name` - (Required) The name of this signal, unique in the Entity.

* `query_text` - (Optional) The KQL query that Azure evaluates. You must set this argument if you omit `signal_definition_name`. The query must have 1 to 5000 characters.

* `evaluation_rule` - (Optional) An `evaluation_rule` block as defined below. You must set this argument if you omit `signal_definition_name`.

* `time_grain` - (Optional) The time range over which Azure evaluates the signal, as an ISO 8601 duration. The value must have 1 to 100 characters. If neither this override nor the Signal Definition specifies a time range, the KQL query must define its own.

* `value_column_name` - (Optional) The numeric column in the query result that Azure compares against the thresholds. The value must have 1 to 100 characters. Defaults to the first column.

* `display_name` - (Optional) The display name of this signal. The display name must have 1 to 260 characters.

* `refresh_interval` - (Optional) How often Azure evaluates the signal. Possible values are `PT1M`, `PT5M`, `PT10M`, `PT15M`, `PT30M`, `PT1H` and `PT2H`. When omitted on a signal that uses `signal_definition_name`, it inherits the interval from that Signal Definition. Otherwise it defaults to `PT1M`.

* `data_unit` - (Optional) The unit of the signal result. The value must have 1 to 100 characters.

* `signal_definition_name` - (Optional) The name of an `azurerm_monitor_health_model_signal_definition` that supplies defaults for omitted overrides. You must still set the signal name, the data source of its group, and the Authentication Setting.

---

An `azure_monitor_workspace` block supports the following:

* `authentication_setting_name` - (Required) The name of the `azurerm_monitor_health_model_authentication_setting` that queries this data source.

* `monitor_workspace_id` - (Required) The ID of the Azure Monitor Workspace to query.

* `signal` - (Optional) One or more `signal` blocks as defined below. You can assign up to 50 signals.

---

A `signal` block within `azure_monitor_workspace` supports the following:

When you set `signal_definition_name`, query fields and `evaluation_rule` are optional overrides. Without it, you must set `query_text` and `evaluation_rule`.

* `name` - (Required) The name of this signal, unique in the Entity.

* `query_text` - (Optional) The PromQL query that Azure evaluates. You must set this argument if you omit `signal_definition_name`. The query must have 1 to 5000 characters.

* `evaluation_rule` - (Optional) An `evaluation_rule` block as defined below. You must set this argument if you omit `signal_definition_name`.

* `time_grain` - (Optional) The time range over which Azure evaluates the signal, as an ISO 8601 duration. The value must have 1 to 100 characters.

* `display_name` - (Optional) The display name of this signal. The display name must have 1 to 260 characters.

* `refresh_interval` - (Optional) How often Azure evaluates the signal. Possible values are `PT1M`, `PT5M`, `PT10M`, `PT15M`, `PT30M`, `PT1H` and `PT2H`. When omitted on a signal that uses `signal_definition_name`, it inherits the interval from that Signal Definition. Otherwise it defaults to `PT1M`.

* `data_unit` - (Optional) The unit of the signal result. The value must have 1 to 100 characters.

* `signal_definition_name` - (Optional) The name of an `azurerm_monitor_health_model_signal_definition` that supplies defaults for omitted overrides. You must still set the signal name, the data source of its group, and the Authentication Setting.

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

---

A `dependency` block supports the following:

* `aggregation_type` - (Required) How this Entity aggregates the health states of its child Entities. Possible values are `WorstOf`, `BestOf`, `MinHealthy` and `MaxNotHealthy`.

* `unit` - (Optional) The unit of the aggregation thresholds. Possible values are `Absolute` and `Percentage`. You must set this argument when `aggregation_type` is `MinHealthy` or `MaxNotHealthy`. Do not set it for `WorstOf` or `BestOf`.

* `unhealthy_threshold` - (Optional) The threshold at which this Entity becomes unhealthy. You must set this argument when `aggregation_type` is `MinHealthy` or `MaxNotHealthy`. Do not set it for `WorstOf` or `BestOf`.

* `degraded_threshold` - (Optional) The threshold at which this Entity becomes degraded. If you omit this argument, the Entity transitions directly between healthy and unhealthy. Do not set it for `WorstOf` or `BestOf`.

* `ignore_unknown_enabled` - (Optional) Whether counting aggregations exclude child Entities that report `Unknown`. Defaults to `true`. This argument has no effect for `WorstOf` or `BestOf`.

---

An `alert` block supports the following:

You must configure `unhealthy`, `degraded`, or both.

* `unhealthy` - (Optional) An `unhealthy` block as defined below.

* `degraded` - (Optional) A `degraded` block as defined below.

---

An `unhealthy` or `degraded` block within `alert` supports the following:

* `severity` - (Required) The severity of the alert. Possible values are `Sev0`, `Sev1`, `Sev2`, `Sev3` and `Sev4`.

* `description` - (Optional) The description of the alert rule. The description must have 1 to 1000 characters.

* `action_group_ids` - (Optional) A list of 1 to 5 Action Group IDs that Azure notifies when the alert fires.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Entity.

* `health_state` - The current health state of this Entity.

* `discovered_by` - The name of the `azurerm_monitor_health_model_discovery_rule` that discovered this Entity. You cannot delete an Entity that a Discovery Rule discovered.

* `dependency_degraded_threshold_configured` - Whether the dependency aggregation of this Entity defines a degraded threshold. Use this attribute to tell a threshold of zero apart from an omitted threshold.

* `health_objective_percentage_configured` - Whether this Entity defines a health objective. Use this attribute to tell a health objective of zero apart from an omitted health objective.

Each `signal_aggregation_group` exports the following attributes:

* `aggregated_health_state` - The health state of the group after its most recent evaluation.

* `unresolved_members` - The signal names that Azure could not resolve during its most recent evaluation.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Entity.
* `read` - (Defaults to 5 minutes) Used when retrieving the Entity.
* `update` - (Defaults to 30 minutes) Used when updating the Entity.
* `delete` - (Defaults to 30 minutes) Used when deleting the Entity.

## Import

Health Model Entities can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_monitor_health_model_entity.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.CloudHealth/healthmodels/model1/entities/entity1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CloudHealth` - 2026-11-01
