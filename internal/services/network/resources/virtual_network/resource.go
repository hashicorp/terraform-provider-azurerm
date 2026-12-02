// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network

import (
	"context"
	"fmt"
	"net/netip"
	"time"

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

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.VirtualNetworkId{}),
		},

		CustomizeDiff: pluginsdk.CustomizeDiffShim(virtualNetworkCustomizeDiff),
	}
}

func checkPrefixOverlap(prefixes []netip.Prefix) error {
	for i := 0; i < len(prefixes)-1; i++ {
		for j := i + 1; j < len(prefixes); j++ {
			if prefixes[i].Overlaps(prefixes[j]) {
				return fmt.Errorf("address space of `summarized_gateway_prefixes` property, `%s` overlaps with `%s`, address space overlapping is not allowed", prefixes[i], prefixes[j])
			}
		}
	}

	return nil
}

func virtualNetworkCustomizeDiff(ctx context.Context, d *pluginsdk.ResourceDiff, _ any) error {
	if rawSummarizedGatewayPrefixes, ok := d.GetOk("summarized_gateway_prefixes"); ok {
		// Check if `summarized_gateway_prefixes` list of prefixes overlap with each other according to portal
		summarizedGatewayPrefixes := rawSummarizedGatewayPrefixes.([]any)
		ipv4Prefixes := make([]netip.Prefix, 0)
		ipv6Prefixes := make([]netip.Prefix, 0)

		for _, summarizedGatewayPrefix := range summarizedGatewayPrefixes {
			prefix, _ := netip.ParsePrefix(summarizedGatewayPrefix.(string))
			if prefix.Addr().Is4() {
				ipv4Prefixes = append(ipv4Prefixes, prefix)
			} else {
				ipv6Prefixes = append(ipv6Prefixes, prefix)
			}
		}

		if err := checkPrefixOverlap(ipv4Prefixes); err != nil {
			return err
		}

		if err := checkPrefixOverlap(ipv6Prefixes); err != nil {
			return err
		}
	}

	return nil
}
