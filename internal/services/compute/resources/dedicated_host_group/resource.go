// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dedicated_host_group

import (
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity

const azureDedicatedHostGroupResourceName = "azurerm_dedicated_host_group"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manage a Dedicated Host Group.",
		Create:      resourceDedicatedHostGroupCreate,
		Read:        resourceDedicatedHostGroupRead,
		Update:      resourceDedicatedHostGroupUpdate,
		Delete:      resourceDedicatedHostGroupDelete,

		Importer: pluginsdk.ImporterValidatingIdentity(&commonids.DedicatedHostGroupId{}),

		Identity: &pluginsdk.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.DedicatedHostGroupId{}),
		},

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(dedicatedHostGroupSchema),
	}
}
