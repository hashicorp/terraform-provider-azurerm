// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ pluginsdk.StateUpgrade = BlobV0ToV1{}

type BlobV0ToV1 struct{}

func (BlobV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},
		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},
		"storage_account_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},
		"storage_container_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},
		"type": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
		"size": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},
		"content_type": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
		"source": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
		"source_uri": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
		"url": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
		"parallelism": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},
		"attempts": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},
	}
}

func (BlobV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		environment := account.From(meta).Environment
		storageDomainSuffix, ok := environment.Storage.DomainSuffix()
		if !ok {
			return nil, fmt.Errorf("could not determine storage endpoint suffix for environment %q", environment.Name)
		}

		blobName := rawState["name"]
		containerName := rawState["storage_container_name"]
		storageAccountName := rawState["storage_account_name"]
		rawState["id"] = fmt.Sprintf("https://%s.blob.%s/%s/%s", storageAccountName, *storageDomainSuffix, containerName, blobName)

		return rawState, nil
	}
}
