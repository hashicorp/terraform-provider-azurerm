// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpn_gateway_connection

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var VPNGatewayResourceName = "azurerm_vpn_gateway"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a VPN Gateway Connection.",
		Create:      resourceVpnGatewayConnectionResourceCreate,
		Read:        resourceVpnGatewayConnectionResourceRead,
		Update:      resourceVpnGatewayConnectionResourceUpdate,
		Delete:      resourceVpnGatewayConnectionResourceDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := commonids.ParseVPNConnectionID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: vpnGatewayConnectionSchema(),

		CustomizeDiff: pluginsdk.CustomizeDiffShim(vpnGatewayConnectionCustomizeDiff),
	}
}

func vpnGatewayConnectionCustomizeDiff(ctx context.Context, d *pluginsdk.ResourceDiff, _ any) error {
	if vpnLinks, ok := d.GetOk("vpn_link"); ok {
		for i := range vpnLinks.([]any) {
			if vpnLinkValue := d.GetRawConfig().AsValueMap()["vpn_link"]; vpnLinkValue.IsKnown() {
				vpnLink := vpnLinkValue.AsValueSlice()[i].AsValueMap()
				sharedKeyOk := !vpnLink["shared_key"].IsNull()
				// Not sure if `GetRawConfig` can be used with `WriteOnly` property, but from the tests it seems to work
				sharedKeyWoOk := !vpnLink["shared_key_wo"].IsNull()
				_, sharedKeyWoVersionOk := d.GetOk(fmt.Sprintf("vpn_link.%d.shared_key_wo_version", i))

				if sharedKeyOk && sharedKeyWoOk {
					return fmt.Errorf("`vpn_link.%d.shared_key` cannot be set at the same time with `vpn_link.%d.shared_key_wo`", i, i)
				} else if sharedKeyWoOk != sharedKeyWoVersionOk {
					return fmt.Errorf("both `vpn_link.%d.shared_key_wo` and `vpn_link.%d.shared_key_wo_version` should be set at the same time", i, i)
				}
			}
		}
	}

	return nil
}
