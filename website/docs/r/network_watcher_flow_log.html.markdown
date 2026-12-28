---
subcategory: "Network"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_network_watcher_flow_log"
description: |-
  Manages a Network Watcher Flow Log.

---

# azurerm_network_watcher_flow_log

Manages a Network Watcher Flow Log.

~> **Note:** The `azurerm_network_watcher_flow_log` creates a new storage lifecycle management rule that overwrites existing rules. Please make sure to use a `storage_account` with no existing management rules, until the [issue](https://github.com/hashicorp/terraform-provider-azurerm/issues/6935) is fixed.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_virtual_network" "test" {
  name                = "example-network"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_network_watcher" "test" {
  name                = "acctestnw"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_storage_account" "test" {
  name                = "acctestsa"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  account_tier               = "Standard"
  account_kind               = "StorageV2"
  account_replication_type   = "LRS"
  https_traffic_only_enabled = true
}

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctestlaw"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  sku                 = "PerGB2018"
}

resource "azurerm_network_watcher_flow_log" "test" {
  network_watcher_name = azurerm_network_watcher.test.name
  resource_group_name  = azurerm_resource_group.example.name
  name                 = "example-log"

  target_resource_id = azurerm_virtual_network.test.id
  storage_account_id = azurerm_storage_account.test.id
  enabled            = true
  filtering_criteria = "Protocol=TCP && DstPort=443"
  record_types       = ["B", "E"]

  retention_policy {
    enabled = true
    days    = 7
  }

  traffic_analytics {
    enabled               = true
    workspace_id          = azurerm_log_analytics_workspace.test.workspace_id
    workspace_region      = azurerm_log_analytics_workspace.test.location
    workspace_resource_id = azurerm_log_analytics_workspace.test.id
    interval_in_minutes   = 10
  }
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the Network Watcher Flow Log. Changing this forces a new resource to be created.

* `network_watcher_name` - (Required) The name of the Network Watcher. Changing this forces a new resource to be created.

* `resource_group_name` - (Required) The name of the resource group in which the Network Watcher was deployed. Changing this forces a new resource to be created.

* `target_resource_id` - (Optional) The ID of the Resource for which to enable flow logs for.

~> **Note:** As of July 30, 2025, it is no longer possible to create new flow logs for Network Security Groups.

* `storage_account_id` - (Required) The ID of the Storage Account where flow logs are stored.

* `enabled` - (Required) Should Network Flow Logging be Enabled?

* `retention_policy` - (Required) A `retention_policy` block as defined below.

---

* `filtering_criteria` - (Optional) An expression specifying which traffic to record in the flow log, for example `Protocol=TCP && DstPort=443`. The maximum length is 1000 characters. If omitted or set to an empty string, traffic is not filtered by an expression.

~> **Note:** Filtering expressions support `Direction`, `SrcIP`, `DstIP`, `SrcPort`, `DstPort`, `Protocol`, `Encryption` and `Action` (`Allow` or `Deny`), with `=` and `!=` comparisons and `&&` and `||` logical operators. Fields and values are case-insensitive and support comma-separated values. `&&` is evaluated before `||`. Parentheses are not supported. See the [Azure filtering documentation](https://learn.microsoft.com/azure/network-watcher/vnet-flow-logs-filtering) for syntax and the [Azure API reference](https://learn.microsoft.com/dotnet/api/azure.resourcemanager.network.flowlogdata.enabledfilteringcriteria) for supported fields.

* `location` - (Optional) The location where the Network Watcher Flow Log resides. Changing this forces a new resource to be created. Defaults to the `location` of the Network Watcher.

* `record_types` - (Optional) A set of flow record types to capture. Possible values are `B` (Begin), `C` (Continuing), `E` (End) and `D` (Deny). If omitted or set to an empty set, record types are not filtered. This can be configured independently of `filtering_criteria`.

* `traffic_analytics` - (Optional) A `traffic_analytics` block as defined below.

* `version` - (Optional) The version (revision) of the flow log. Possible values are `1`, `2` and `5`. Defaults to `1`.

* `tags` - (Optional) A mapping of tags which should be assigned to the Network Watcher Flow Log.

---

The `retention_policy` block supports the following:

* `enabled` - (Required) Boolean flag to enable/disable retention.

* `days` - (Required) The number of days to retain flow log records.
 
---

The `traffic_analytics` block supports the following:

* `enabled` - (Required) Boolean flag to enable/disable traffic analytics.

* `workspace_id` - (Required) The resource GUID of the attached workspace.

* `workspace_region` - (Required) The location of the attached workspace.

* `workspace_resource_id` - (Required) The resource ID of the attached workspace.

* `interval_in_minutes` - (Optional) How frequently service should do flow analytics in minutes. Defaults to `60`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Network Watcher.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Network Watcher Flow Log.
* `read` - (Defaults to 5 minutes) Used when retrieving the Network Watcher Flow Log.
* `update` - (Defaults to 30 minutes) Used when updating the Network Watcher Flow Log.
* `delete` - (Defaults to 30 minutes) Used when deleting the Network Watcher Flow Log.

## Import

Network Watcher Flow Logs can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_network_watcher_flow_log.watcher1 /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/mygroup1/providers/Microsoft.Network/networkWatchers/watcher1/flowLogs/log1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Network` - 2025-07-01
