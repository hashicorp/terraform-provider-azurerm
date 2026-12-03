// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"errors"
	"fmt"
	"time"

	clientsaccount "github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ pluginsdk.StateUpgrade = RegistryV1ToV2{}

type RegistryV1ToV2 struct{}

func (RegistryV1ToV2) Schema() map[string]*pluginsdk.Schema {
	return registrySchemaForV0AndV1()
}

func (RegistryV1ToV2) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		// Basic's been renamed Classic to allow for "ManagedBasic" ¯\_(ツ)_/¯
		rawState["sku"] = "Classic"

		storageAccountId := ""
		if v, ok := rawState["storage_account"]; ok {
			subscriptionId := clientsaccount.From(meta).SubscriptionId
			ctx, cancel := context.WithTimeout(clientsaccount.StopContext(meta), time.Minute*5)
			defer cancel()

			raw := v.(*pluginsdk.Set).List()
			rawVals := raw[0].(map[string]any)
			storageAccountName := rawVals["name"].(string)

			account, err := storageclient.From(meta).FindAccount(ctx, subscriptionId, storageAccountName)
			if err != nil {
				return nil, fmt.Errorf("finding Storage Account %q: %+v", storageAccountName, err)
			}

			storageAccountId = account.StorageAccountId.ID()
		}

		if storageAccountId == "" {
			return rawState, errors.New("unable to determine storage account ID")
		}

		return rawState, nil
	}
}
