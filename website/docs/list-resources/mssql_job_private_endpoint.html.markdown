---
subcategory: "Database"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_mssql_job_private_endpoint"
description: |-
  Lists Elastic Job Private Endpoint resources.
---

# List resource: azurerm_mssql_job_private_endpoint

Lists Elastic Job Private Endpoint resources.

## Example Usage

### List Elastic Job Private Endpoints in an Elastic Job Agent

```hcl
list "azurerm_mssql_job_private_endpoint" "example" {
  provider = azurerm
  config {
    job_agent_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myresourcegroup/providers/Microsoft.Sql/servers/myserver/jobAgents/myjobagent"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `job_agent_id` - (Required) The ID of the Elastic Job Agent to query.
