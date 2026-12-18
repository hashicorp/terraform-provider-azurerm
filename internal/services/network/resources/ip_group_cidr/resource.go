// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ip_group_cidr

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages IP Group CIDR records.",
		Create:      resourceIpGroupCidrCreate,
		Read:        resourceIpGroupCidrRead,
		Delete:      resourceIpGroupCidrDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.IpGroupCidrID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(ipGroupCidrSchema),
	}
}
