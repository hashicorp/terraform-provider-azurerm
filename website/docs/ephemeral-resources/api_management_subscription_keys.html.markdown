---
subcategory: "API Management"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_api_management_subscription_keys"
description: |-
  Gets the Keys of an existing API Management Subscription.
---

# Ephemeral: azurerm_api_management_subscription_keys

~> **Note:** Ephemeral Resources are supported in Terraform 1.10 and later.

Use this to access the Keys of an existing API Management Subscription without persisting them in state.

## Example Usage

```hcl
data "azurerm_api_management_subscription" "example" {
  api_management_id = "example-apim"
  subscription_id   = "example-subscription-id"
}

ephemeral "azurerm_api_management_subscription_keys" "example" {
  api_management_subscription_id = data.azurerm_api_management_subscription.example.id
}
```

## Arguments Reference

The following arguments are supported:

* `api_management_subscription_id` - (Required) The ID of the API Management Subscription.

## Attributes Reference

The following attributes are exported:

* `primary_key` - The primary key of the API Management Subscription.

* `secondary_key` - The secondary key of the API Management Subscription.
