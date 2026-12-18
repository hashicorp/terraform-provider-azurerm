// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_encryption_scope

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/encryptionscopes"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Encryption Scope.",
		Read:        dataSourceStorageEncryptionScopeRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this Storage Encryption Scope.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.StorageEncryptionScopeName,
				},

				"storage_account_id": {
					Description:  "The ID of the Storage Account where this Storage Encryption Scope exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: commonids.ValidateStorageAccountID,
				},

				"source": {
					Description: "The source of the Storage Encryption Scope.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"key_vault_key_id": {
					Description: "The ID of the Key Vault Key.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceStorageEncryptionScopeRead(d *pluginsdk.ResourceData, meta any) error {
	client := storageclient.From(meta).ResourceManager.EncryptionScopes
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	accountId, err := commonids.ParseStorageAccountID(d.Get("storage_account_id").(string))
	if err != nil {
		return err
	}

	id := encryptionscopes.NewEncryptionScopeID(accountId.SubscriptionId, accountId.ResourceGroupName, accountId.StorageAccountName, d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			keyVaultKeyUri := ""
			if props.KeyVaultProperties != nil && props.KeyVaultProperties.KeyUri != nil {
				keyVaultKeyUri = *props.KeyVaultProperties.KeyUri
			}
			d.Set("key_vault_key_id", keyVaultKeyUri)

			d.Set("source", pointer.FromEnum(props.Source))
		}
	}

	return nil
}
