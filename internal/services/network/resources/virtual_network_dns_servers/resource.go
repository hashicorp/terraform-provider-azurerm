// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_dns_servers

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages the DNS servers associated with a Virtual Network.",
		Create:      resourceVirtualNetworkDnsServersCreate,
		Read:        resourceVirtualNetworkDnsServersRead,
		Update:      resourceVirtualNetworkDnsServersUpdate,
		Delete:      resourceVirtualNetworkDnsServersDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.VirtualNetworkDnsServersID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(virtualNetworkDnsServersSchema),
	}
}
