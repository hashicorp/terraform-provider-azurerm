// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_peering

import (
	"time"

	"context"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkpeerings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity

// subnetNamesChangePeeringKind reports whether a change to one of the subnet name lists
// switches the peering between a complete virtual network peering and a subnet peering.
// Going from empty to populated, or populated to empty, is that switch. Editing the
// contents of an already-populated list is not.
func subnetNamesChangePeeringKind(old, new interface{}) bool {
	wasSubnetPeering := len(old.([]interface{})) > 0
	isSubnetPeering := len(new.([]interface{})) > 0
	return wasSubnetPeering != isSubnetPeering
}

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Virtual Network peering which allows resources to access other resources in the linked Virtual Network.",
		Create:      resourceVirtualNetworkPeeringCreate,
		Read:        resourceVirtualNetworkPeeringRead,
		Update:      resourceVirtualNetworkPeeringUpdate,
		Delete:      resourceVirtualNetworkPeeringDelete,

		// A peering is either a complete virtual network peering or a subnet peering, and
		// Azure fixes that at creation. `peer_complete_virtual_networks_enabled` and
		// `only_ipv6_peering_enabled` are already ForceNew for that reason, but adding or
		// removing subnet names switches the same setting implicitly: the update returns
		// 200, the service ignores it, and every subsequent plan shows the change again.
		// Recreate when the peering changes kind. Editing the list of an existing subnet
		// peering is left as an in-place update.
		// Issue: https://github.com/hashicorp/terraform-provider-azurerm/issues/31992
		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			pluginsdk.ForceNewIfChange("local_subnet_names", func(ctx context.Context, old, new, meta interface{}) bool {
				return subnetNamesChangePeeringKind(old, new)
			}),

			pluginsdk.ForceNewIfChange("remote_subnet_names", func(ctx context.Context, old, new, meta interface{}) bool {
				return subnetNamesChangePeeringKind(old, new)
			}),
		),

		Importer: pluginsdk.ImporterValidatingIdentity(&virtualnetworkpeerings.VirtualNetworkPeeringId{}),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&virtualnetworkpeerings.VirtualNetworkPeeringId{}),
		},
		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: virtualNetworkPeeringSchema(),
	}
}
