// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_virtual_network_swift_connection

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/web/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an App Service Virtual Network Association for [Regional VNet Integration](https://learn.microsoft.com/azure/app-service/web-sites-integrate-with-vnet#regional-vnet-integration).",
		Create:      resourceAppServiceVirtualNetworkSwiftConnectionCreate,
		Read:        resourceAppServiceVirtualNetworkSwiftConnectionRead,
		Update:      resourceAppServiceVirtualNetworkSwiftConnectionUpdate,
		Delete:      resourceAppServiceVirtualNetworkSwiftConnectionDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.VirtualNetworkSwiftConnectionID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(appServiceVirtualNetworkSwiftConnectionSchema),
	}
}
