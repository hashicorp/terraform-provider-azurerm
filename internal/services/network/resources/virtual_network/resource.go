// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network

import (
	"time"

	"context"
	"fmt"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Virtual Network including any configured subnets. Each subnet can optionally be configured with a security group to be associated with the subnet.",
		Create:      resourceVirtualNetworkCreate,
		Read:        resourceVirtualNetworkRead,
		Update:      resourceVirtualNetworkUpdate,
		Delete:      resourceVirtualNetworkDelete,
		Importer:    pluginsdk.ImporterValidatingIdentity(&commonids.VirtualNetworkId{}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: resourceVirtualNetworkSchema(),

		CustomizeDiff: pluginsdk.CustomizeDiffShim(resourceVirtualNetworkSubnetValidateAddressPrefixOrIPAddressPool),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.VirtualNetworkId{}),
		},
	}
}

func resourceVirtualNetworkSubnetValidateAddressPrefixOrIPAddressPool(ctx context.Context, d *pluginsdk.ResourceDiff, _ any) error {
	if v, ok := d.GetOk("subnet"); ok {
		subnets := v.(*pluginsdk.Set).List()
		for i, subnetRaw := range subnets {
			subnet := subnetRaw.(map[string]any)

			hasAddressPrefixes := false
			if addressPrefixes, ok := subnet["address_prefixes"].([]any); ok && len(addressPrefixes) > 0 {
				hasAddressPrefixes = true
			}

			hasIPAddressPool := false
			if ipAddressPool, ok := subnet["ip_address_pool"].([]any); ok && len(ipAddressPool) > 0 {
				hasIPAddressPool = true
			}

			if hasAddressPrefixes && hasIPAddressPool {
				subnetName := "unknown"
				if name, ok := subnet["name"].(string); ok {
					subnetName = name
				}
				return fmt.Errorf("subnet %d (%q): only one of `address_prefixes` or `ip_address_pool` can be specified", i, subnetName)
			}

			if !hasAddressPrefixes && !hasIPAddressPool {
				subnetName := "unknown"
				if name, ok := subnet["name"].(string); ok {
					subnetName = name
				}
				return fmt.Errorf("subnet %d (%q): one of `address_prefixes` or `ip_address_pool` must be specified", i, subnetName)
			}
		}
	}

	return nil
}
