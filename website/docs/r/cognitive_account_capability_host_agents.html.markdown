---
layout: "azurerm"
page_title: "Resource: azurerm_cognitive_account_capability_host_agents"
subcategory: "Cognitive Services"
description: |-
  Manages a Cognitive Services (Microsoft Foundry) Account Capability Host of kind Agents, used to enable Foundry Agent Service at the account level.
---

# azurerm_cognitive_account_capability_host_agents

Manages a Cognitive Services (Microsoft Foundry) Account Capability Host of kind `Agents`, used to enable Foundry Agent Service at the account level.

## Example Usage

```terraform
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_cognitive_account" "example" {
  name                       = "example-cognitive-account"
  location                   = azurerm_resource_group.example.location
  resource_group_name        = azurerm_resource_group.example.name
  kind                       = "AIServices"
  sku_name                   = "S0"
  project_management_enabled = true
  custom_subdomain_name      = "example-cognitive-account"

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_cognitive_account_capability_host_agents" "example" {
  cognitive_account_id = azurerm_cognitive_account.example.id
}
```

## Arguments Reference

The following arguments are supported:

* `cognitive_account_id` - (Required) The ID of the Cognitive Account. Changing this value forces a new resource to be created.

---

* `ai_services_connection_id` - (Optional) The ID of a Cognitive Services Account Connection used to provide AI services (e.g. Azure OpenAI model deployments). Changing this value forces a new resource to be created.
* `description` - (Optional) The description of the Cognitive Services Account Capability Host. Value must not be empty. Changing this value forces a new resource to be created.
* `storage_connection_id` - (Optional) The ID of a Cognitive Services Account Connection used for file storage. Required when using `thread_storage_connection_id` and `vector_store_connection_id`. Changing this value forces a new resource to be created.
* `subnet_id` - (Optional) The ID of the Subnet used to set up the Capability Host. Changing this value forces a new resource to be created.
* `thread_storage_connection_id` - (Optional) The ID of a Cognitive Services Account Connection used for thread (conversation) storage. Required when using `storage_connection_id` and `vector_store_connection_id`. Changing this value forces a new resource to be created.
* `vector_store_connection_id` - (Optional) The ID of a Cognitive Services Account Connection used as a vector store. Required when using `storage_connection_id` and `thread_storage_connection_id`. Changing this value forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the Resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the resource.
* `read` - (Defaults to 5 minutes) Used when retrieving the resource.
* `delete` - (Defaults to 30 minutes) Used when deleting the resource.

## Import

This resource can be imported using its resource ID, e.g.

```shell
terraform import azurerm_cognitive_account_capability_host_agents.example "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.CognitiveServices/accounts/example-cognitive-account/capabilityHosts/default"
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CognitiveServices` - 2026-03-01
