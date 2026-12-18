---
subcategory: "Network"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_public_ip_prefix"
description: |-
  Manages a Public IP Prefix.
---

# azurerm_public_ip_prefix

Manages a Public IP Prefix.

## Example Usage

### IPv4 Prefix

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_public_ip_prefix" "example" {
  name                = "acceptanceTestPublicIpPrefix1"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name

  prefix_length = 31

  tags = {
    environment = "Production"
  }
}
```

### IPv6 Prefix

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_public_ip_prefix" "example" {
  name                = "acceptanceTestPublicIpPrefix2"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name

  ip_version    = "IPv6"
  prefix_length = 127
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) Specifies the name of the Public IP Prefix resource . Changing this forces a new resource to be created.

* `resource_group_name` - (Required) The name of the resource group in which to create the Public IP Prefix. Changing this forces a new resource to be created.

* `location` - (Required) Specifies the supported Azure location where the resource exists. Changing this forces a new resource to be created.

* `custom_ip_prefix_id` - (Optional) The Custom IP Prefix ID associated with the Public IP Prefix. Changing this forces a new resource to be created.

-> **Note:** When `ip_version` is set to `IPv6`, `custom_ip_prefix_id` must reference a regional (child) range rather than a global (parent) range. For more details on creating a Public IP Prefix from a custom IP prefix, see [here](https://learn.microsoft.com/azure/virtual-network/ip-services/manage-custom-ip-address-prefix#create-a-public-ip-prefix-from-a-custom-ip-prefix).

* `edge_zone` - (Optional) Specifies the Edge Zone within the Azure Region where this Public IP Prefix should exist. Changing this forces a new resource to be created.

~> **Note:** A recreated Public IP Prefix is allocated a different IP range. To avoid unexpectedly replacing an existing Public IP Prefix which is already within an Edge Zone (for example one which has been imported), omitting or removing `edge_zone` from the configuration will not force a new resource to be created. To intentionally recreate an existing Edge Zone Public IP Prefix in the parent region, replace the resource explicitly (for example using `terraform apply -replace`).

* `sku` - (Optional) The SKU of the Public IP Prefix. Possible values are `Standard` and `StandardV2`. Defaults to `Standard`.

* `sku_tier` - (Optional) The SKU Tier that should be used for the Public IP Prefix. Possible values are `Regional` and `Global`. Defaults to `Regional`. Changing this forces a new resource to be created.

-> **Note:** When `sku_tier` is set to `Global`, `sku` must be set to `Standard`.

* `ip_version` - (Optional) The IP Version to use, `IPv6` or `IPv4`. Changing this forces a new resource to be created. Default is `IPv4`. The chosen IP version determines the valid range for `prefix_length` - see below.

* `prefix_length` - (Optional) Specifies the number of bits of the prefix. The valid values depend on the `ip_version`. Defaults to `28` for IPv4 and `124` for IPv6 (both allocate 16 addresses). Changing this forces a new resource to be created.

  For **IPv4** (`ip_version = "IPv4"`), the supported prefix sizes are `/28` (16 addresses), `/29` (8 addresses), `/30` (4 addresses), and `/31` (2 addresses).

  For **IPv6** (`ip_version = "IPv6"`), the supported prefix sizes are `/124` (16 addresses), `/125` (8 addresses), `/126` (4 addresses), and `/127` (2 addresses).

-> **Note:** Larger IP prefixes may be available with a [subscription limit increase](https://learn.microsoft.com/azure/azure-portal/supportability/networking-quota-requests) or when deriving from a [Custom IP Prefix](https://learn.microsoft.com/azure/virtual-network/ip-services/create-custom-ip-address-prefix-ipv6-portal).

-> **Note:** There may be Public IP address limits on the subscription. [More information available here](https://docs.microsoft.com/azure/azure-subscription-service-limits?toc=%2fazure%2fvirtual-network%2ftoc.json#publicip-address).

* `tags` - (Optional) A mapping of tags to assign to the resource.

* `zones` - (Optional) Specifies a list of Availability Zones in which this Public IP Prefix should be located. Changing this forces a new Public IP Prefix to be created.

-> **Note:** Availability Zones are [only supported in several regions at this time](https://docs.microsoft.com/azure/availability-zones/az-overview).

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The Public IP Prefix ID.
* `ip_prefix` - The IP address prefix value that was allocated.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Public IP Prefix.
* `read` - (Defaults to 5 minutes) Used when retrieving the Public IP Prefix.
* `update` - (Defaults to 30 minutes) Used when updating the Public IP Prefix.
* `delete` - (Defaults to 30 minutes) Used when deleting the Public IP Prefix.

## Import

Public IP Prefixes can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_public_ip_prefix.myPublicIpPrefix /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/mygroup1/providers/Microsoft.Network/publicIPPrefixes/myPublicIpPrefix1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Network` - 2025-07-01
