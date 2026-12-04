---
subcategory: "Monitor Health Models"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_monitor_health_model"
description: |-
  Manages an Azure Monitor Health Model.
---

# azurerm_monitor_health_model

Manages an Azure Monitor Health Model.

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

  tags = {
    environment = "production"
  }
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of this Health Model. The name must have 3 to 44 characters. It must start with a letter, end with a letter or a number, and contain only letters, numbers, and hyphens. Changing this forces a new resource to be created.

* `resource_group_name` - (Required) The name of the Resource Group where the Health Model should exist. Changing this forces a new resource to be created.

* `location` - (Required) The Azure Region where the Health Model should exist. Changing this forces a new resource to be created.

~> **Note:** You can create a Health Model in a different region than the resources that it monitors. Run `az provider show --namespace Microsoft.CloudHealth --query "resourceTypes[?resourceType=='healthmodels'].locations[]"` to list the supported regions. Do not assume that the region of the Resource Group is supported.

* `identity` - (Optional) An `identity` block as defined below.

~> **Note:** The Managed Identity of the Health Model needs the `Reader` role on each scope that it monitors. If it has only `Monitoring Reader`, signals report `Unknown`.

* `tags` - (Optional) A mapping of tags to assign to this Health Model.

---

An `identity` block supports the following:

* `type` - (Required) The type of Managed Service Identity for this Health Model. Possible values are `SystemAssigned`, `UserAssigned` and `SystemAssigned, UserAssigned`.

* `identity_ids` - (Optional) A list of User Assigned Managed Identity IDs for this Health Model. Set this argument when `type` is `UserAssigned` or `SystemAssigned, UserAssigned`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Health Model.

* `identity` - An `identity` block as defined below.

* `root_entity_id` - The ID of the root Entity that Azure creates for this Health Model.

* `root_entity_name` - The name of the root Entity that Azure creates for this Health Model.

---

An `identity` block exports the following:

* `principal_id` - The Principal ID of the System Assigned Managed Service Identity for this Health Model.

* `tenant_id` - The Tenant ID of the System Assigned Managed Service Identity for this Health Model.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Health Model.
* `read` - (Defaults to 5 minutes) Used when retrieving the Health Model.
* `update` - (Defaults to 30 minutes) Used when updating the Health Model.
* `delete` - (Defaults to 30 minutes) Used when deleting the Health Model.

## Import

Health Models can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_monitor_health_model.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.CloudHealth/healthmodels/model1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.CloudHealth` - 2026-11-01
