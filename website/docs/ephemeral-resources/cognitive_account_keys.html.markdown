---
subcategory: "Cognitive Services"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_cognitive_account_keys"
description: |-
  Gets the Access Keys of an existing Cognitive Services Account.
---

# Ephemeral: azurerm_cognitive_account_keys

~> **Note:** Ephemeral Resources are supported in Terraform 1.10 and later.

Use this to access the Access Keys of an existing Cognitive Services Account without persisting them in state.

## Example Usage

```hcl
data "azurerm_cognitive_account" "example" {
  name                = "example-account"
  resource_group_name = "cognitive_account_rg"
}

ephemeral "azurerm_cognitive_account_keys" "example" {
  cognitive_account_id = data.azurerm_cognitive_account.example.id
}
```

## Arguments Reference

The following arguments are supported:

* `cognitive_account_id` - (Required) The ID of the Cognitive Services Account.

## Attributes Reference

The following attributes are exported:

* `primary_access_key` - The primary access key of the Cognitive Services Account.

* `secondary_access_key` - The secondary access key of the Cognitive Services Account.
