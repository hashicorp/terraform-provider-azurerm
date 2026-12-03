// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"fmt"
	"log"
	"strings"

	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/accounts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/file/shares"
)

var _ pluginsdk.StateUpgrade = ShareV1ToV2{}

type ShareV1ToV2 struct{}

func (s ShareV1ToV2) Schema() map[string]*pluginsdk.Schema {
	return shareSchemaForV0AndV1()
}

func (s ShareV1ToV2) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		id := rawState["id"].(string)

		// name/resourceGroup/accountName
		parsedId := strings.Split(id, "/")
		if len(parsedId) != 3 {
			return rawState, fmt.Errorf("expected 3 segments in the ID but got %d", len(parsedId))
		}

		shareName := parsedId[0]
		accountName := parsedId[2]

		accountId := accounts.AccountId{
			AccountName:   accountName,
			SubDomainType: "file",
			DomainSuffix:  storageclient.From(meta).StorageDomainSuffix,
		}

		newResourceId := shares.NewShareID(accountId, shareName)
		log.Printf("[DEBUG] Updating Resource ID from %q to %q", id, newResourceId)

		rawState["id"] = newResourceId.ID()

		return rawState, nil
	}
}
