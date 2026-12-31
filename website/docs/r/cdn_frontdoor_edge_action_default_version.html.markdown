---
subcategory: "CDN"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_cdn_frontdoor_edge_action_default_version"
description: |-
  Manages which version is the default version of a Front Door (standard/premium) Edge Action.
---

# azurerm_cdn_frontdoor_edge_action_default_version

Manages which version is the default version of a Front Door (standard/premium) Edge Action. The default version runs for all requests, unless an execution filter selects another version.

~> **Note:** The first version created for an Edge Action automatically becomes its default version. Only a version with successfully deployed code can be made the default version. Deleting this resource leaves the default version unchanged, unless `cdn_frontdoor_edge_action_version_id_on_destroy` is set.

~> **Note:** The default version can't be deleted while the Edge Action has other versions. To destroy an Edge Action together with its versions, set `cdn_frontdoor_edge_action_version_id_on_destroy` to the version which is destroyed last (`v1` in the example below) and apply that change before destroying, otherwise the destroy will fail when another version is the default. Replacing the version which is currently the default fails for the same reason, so make another version the default in a separate apply first.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_cdn_frontdoor_edge_action" "example" {
  name                = "exampleedgeaction"
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_cdn_frontdoor_edge_action_version" "v1" {
  name                         = "v1"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.example.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64 = base64encode(<<-EOT
    function handler(event) {
        event.response.headers["x-example"] = "v1";
        return event;
    }
  EOT
  )
}

resource "azurerm_cdn_frontdoor_edge_action_version" "v2" {
  name                         = "v2"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.example.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64 = base64encode(<<-EOT
    function handler(event) {
        event.response.headers["x-example"] = "v2";
        return event;
    }
  EOT
  )

  depends_on = [azurerm_cdn_frontdoor_edge_action_version.v1]
}

resource "azurerm_cdn_frontdoor_edge_action_default_version" "example" {
  cdn_frontdoor_edge_action_id                    = azurerm_cdn_frontdoor_edge_action.example.id
  cdn_frontdoor_edge_action_version_id            = azurerm_cdn_frontdoor_edge_action_version.v2.id
  cdn_frontdoor_edge_action_version_id_on_destroy = azurerm_cdn_frontdoor_edge_action_version.v1.id
}
```

## Arguments Reference

The following arguments are supported:

* `cdn_frontdoor_edge_action_id` - (Required) The ID of the Front Door Edge Action. Changing this forces a new resource to be created.

* `cdn_frontdoor_edge_action_version_id` - (Required) The ID of the Front Door Edge Action Version which should be the default version. The version must belong to the Edge Action specified in `cdn_frontdoor_edge_action_id` and have successfully deployed code.

* `cdn_frontdoor_edge_action_version_id_on_destroy` - (Optional) The ID of the Front Door Edge Action Version which should become the default version when this resource is deleted. The version must belong to the Edge Action specified in `cdn_frontdoor_edge_action_id` and have successfully deployed code. The default version is left unchanged when this isn't set or the version no longer exists.

~> **Note:** When `cdn_frontdoor_edge_action_version_id_on_destroy` is set, removing only this resource from the configuration also changes which version runs for live traffic. This argument can't be read from the API, so after importing this resource it must be applied before it takes effect.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Front Door Edge Action.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Edge Action Default Version.
* `read` - (Defaults to 5 minutes) Used when retrieving the Edge Action Default Version.
* `update` - (Defaults to 30 minutes) Used when updating the Edge Action Default Version.
* `delete` - (Defaults to 30 minutes) Used when deleting the Edge Action Default Version.

## Import

Edge Action Default Versions can be imported using the `resource id` of the Edge Action, e.g.

```shell
terraform import azurerm_cdn_frontdoor_edge_action_default_version.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/resourceGroup1/providers/Microsoft.Cdn/edgeActions/edgeAction1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Cdn` - 2026-10-01
