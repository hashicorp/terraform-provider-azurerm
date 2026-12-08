// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ pluginsdk.StateUpgrade = TableV1ToV2{}

type TableV1ToV2 struct{}

func (TableV1ToV2) Schema() map[string]*pluginsdk.Schema {
	return tableSchemaV0AndV1()
}

func (TableV1ToV2) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	// this should have been applied from pre-0.12 migration system; backporting just in-case
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		tableName := rawState["name"].(string)
		accountName := rawState["storage_account_name"].(string)
		environment := account.From(meta).Environment
		storageDomainSuffix, ok := environment.Storage.DomainSuffix()
		if !ok {
			return nil, fmt.Errorf("could not determine Storage domain suffix for environment %q", environment.Name)
		}

		id := rawState["id"].(string)
		newResourceID := fmt.Sprintf("https://%s.table.%s/Tables('%s')", accountName, *storageDomainSuffix, tableName)
		log.Printf("[DEBUG] Updating ID from %q to %q", id, newResourceID)

		rawState["id"] = newResourceID
		return rawState, nil
	}
}
