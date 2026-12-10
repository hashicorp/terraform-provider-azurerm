// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package powerbi_embedded

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/powerbidedicated/2021-01-01/capacities"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a PowerBI Embedded.",
		Create:      resourcePowerBIEmbeddedCreate,
		Read:        resourcePowerBIEmbeddedRead,
		Update:      resourcePowerBIEmbeddedUpdate,
		Delete:      resourcePowerBIEmbeddedDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := capacities.ParseCapacityID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(powerbiEmbeddedSchema),
	}
}
