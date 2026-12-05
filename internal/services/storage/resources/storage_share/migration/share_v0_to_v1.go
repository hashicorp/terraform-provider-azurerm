// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ pluginsdk.StateUpgrade = ShareV0ToV1{}

type ShareV0ToV1 struct{}

func (ShareV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return shareSchemaForV0AndV1()
}

func (ShareV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	// this should have been applied from pre-0.12 migration system; backporting just in-case
	return func(ctx context.Context, rawState map[string]any, _ any) (map[string]any, error) {
		shareName := rawState["name"].(string)
		resourceGroup := rawState["resource_group_name"].(string)
		accountName := rawState["storage_account_name"].(string)

		id := rawState["id"].(string)
		newResourceID := fmt.Sprintf("%s/%s/%s", shareName, resourceGroup, accountName)
		log.Printf("[DEBUG] Updating ID from %q to %q", id, newResourceID)

		rawState["id"] = newResourceID
		return rawState, nil
	}
}

// this schema was used for both V0 and V1
func shareSchemaForV0AndV1() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},
		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},
		"storage_account_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},
		"quota": {
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      5120,
			ValidateFunc: validation.IntBetween(1, 5120),
		},
		"url": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}
