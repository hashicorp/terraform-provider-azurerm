// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type StorageIDValidationFunc func(id, storageDomainSuffix string) error

// ImporterValidatingStorageResourceId is similar to pluginsdk.ImporterValidatingResourceId whilst additionally passing in
// the storage domain suffix for the current environment/cloud, so that the domain component of the ID can be validated.
func ImporterValidatingStorageResourceId(validateFunc StorageIDValidationFunc) *schema.ResourceImporter {
	return ImporterValidatingStorageResourceIdThen(validateFunc, nil)
}

// ImporterValidatingStorageResourceIdThen is similar to pluginsdk.ImporterValidatingResourceIdThen whilst additionally passing in
// the storage domain suffix for the current environment/cloud, so that the domain component of the ID can be validated.
func ImporterValidatingStorageResourceIdThen(validateFunc StorageIDValidationFunc, thenFunc pluginsdk.ImporterFunc) *schema.ResourceImporter {
	return &schema.ResourceImporter{
		StateContext: func(ctx context.Context, d *pluginsdk.ResourceData, meta any) ([]*pluginsdk.ResourceData, error) {
			storageDomainSuffix := storageclient.From(meta).StorageDomainSuffix
			log.Printf("[DEBUG] Importing Storage Resource - parsing %q using domain suffix %q", d.Id(), storageDomainSuffix)
			if err := validateFunc(d.Id(), storageDomainSuffix); err != nil {
				return []*pluginsdk.ResourceData{d}, err
			}

			if thenFunc != nil {
				return thenFunc(ctx, d, meta)
			}

			return []*pluginsdk.ResourceData{d}, nil
		},
	}
}
