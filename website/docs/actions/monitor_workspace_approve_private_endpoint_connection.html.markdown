---
subcategory: "Monitor"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_workspace_approve_private_endpoint_connection"
description: |-
  Approves a pending private endpoint connection to an Azure Monitor Workspace.
---

# Action: azurerm_monitor_workspace_approve_private_endpoint_connection

Approves the pending private endpoint connection from a Private Endpoint to an Azure Monitor Workspace. This is needed when the Private Endpoint is created with `is_manual_connection` set to `true`, for example when it is in a different subscription or tenant from the workspace and is approved by the owner of the workspace.

If the connection is already approved the action completes successfully. A connection that has been rejected cannot be approved, and the action returns an error.

~> **Note:** The identity running Terraform must have permission to read the Azure Monitor Workspace and to approve private endpoint connections on it.

## Example Usage

This example approves the connection straight after Terraform creates the Private Endpoint. `caller.id` supplies the ID of the Private Endpoint. Terraform 1.16 or later is required for the `caller` feature.

```terraform
resource "azurerm_monitor_workspace" "example" {
  name                = "example-workspace"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
}

action "azurerm_monitor_workspace_approve_private_endpoint_connection" "example" {
  config {
    monitor_workspace_id = azurerm_monitor_workspace.example.id
    private_endpoint_id  = caller.id
  }
}

resource "azurerm_private_endpoint" "example" {
  name                = "example-endpoint"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  subnet_id           = azurerm_subnet.example.id

  private_service_connection {
    name                           = "example-connection"
    private_connection_resource_id = azurerm_monitor_workspace.example.id
    subresource_names              = ["prometheusMetrics"]
    is_manual_connection           = true
    request_message                = "Please approve"
  }

  lifecycle {
    action_trigger {
      events     = [after_create]
      actions    = [action.azurerm_monitor_workspace_approve_private_endpoint_connection.example]
      on_failure = halt
    }
  }
}
```

## Argument Reference

This action supports the following arguments:

* `monitor_workspace_id` - (Required) The ID of the Azure Monitor Workspace that owns the private endpoint connection.

* `private_endpoint_id` - (Required) The ID of the Private Endpoint whose connection to the Azure Monitor Workspace should be approved.

* `description` - (Optional) The message recorded against the approval. Defaults to `Approved by Terraform`.
