---
subcategory: "SRE Agents"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_sre_agent_connector"
description: |-
  Lists SRE Agent Connector resources.
---

# List resource: azurerm_sre_agent_connector

Lists SRE Agent Connector resources.

## Example Usage

```hcl
list "azurerm_sre_agent_connector" "example" {
  provider = azurerm
  config {
    sre_agent_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/existing-resource-group/providers/Microsoft.App/agents/existing-sre-agent"
  }
}
```

~> **Note:** Listing requires the `Microsoft.App/agents/listConnectorsWithSecrets/action` permission to retrieve connector configuration, including sensitive values.

## Argument Reference

This list resource supports the following arguments:

* `sre_agent_id` - (Required) The ID of the SRE Agent to query.
