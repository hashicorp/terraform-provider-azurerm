// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_container

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/accounts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/containers"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Container.",
		Read:        dataSourceStorageContainerRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Container.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"storage_account_id": {
					Description:  "The ID of the Storage Account where the Container exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: commonids.ValidateStorageAccountID,
				},

				"container_access_type": {
					Description: "The Access Level configured for this Container.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_encryption_scope": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"encryption_scope_override_enabled": {
					Description: "Whether blobs are allowed to override the default encryption scope for this container.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"metadata": helpers.MetaDataComputedSchema(),

				"has_immutability_policy": {
					Description: "Whether an Immutability Policy is configured on this Storage Container.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"has_legal_hold": {
					Description: "Whether a legal hold is configured on this Storage Container.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"url": {
					Description: "The data plane URL of the Storage Container in the format of `<storage blob endpoint>/<container name>`. E.g. `https://example.blob.core.windows.net/mycontainer`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceStorageContainerRead(d *pluginsdk.ResourceData, meta any) error {
	containerClient := storageclient.From(meta).ResourceManager.BlobContainers
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	containerName := d.Get("name").(string)

	accountId, err := commonids.ParseStorageAccountID(d.Get("storage_account_id").(string))
	if err != nil {
		return err
	}

	id := commonids.NewStorageContainerID(accountId.SubscriptionId, accountId.ResourceGroupName, accountId.StorageAccountName, containerName)

	container, err := containerClient.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if model := container.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("name", containerName)
			d.Set("container_access_type", containerAccessTypeConversionMap[pointer.FromEnum(props.PublicAccess)])

			d.Set("default_encryption_scope", props.DefaultEncryptionScope)
			d.Set("encryption_scope_override_enabled", !pointer.From(props.DenyEncryptionScopeOverride))

			if err = d.Set("metadata", helpers.FlattenMetaData(pointer.From(props.Metadata))); err != nil {
				return fmt.Errorf("setting `metadata`: %+v", err)
			}

			d.Set("has_immutability_policy", props.HasImmutabilityPolicy)
			d.Set("has_legal_hold", props.HasLegalHold)
		}
	}

	account, err := storageclient.From(meta).GetAccount(ctx, commonids.NewStorageAccountID(id.SubscriptionId, id.ResourceGroupName, id.StorageAccountName))
	if err != nil {
		return fmt.Errorf("retrieving Account for Container %q: %+v", id, err)
	}

	// Determine the blob endpoint, so we can build a data plane ID
	endpoint, err := account.DataPlaneEndpoint(storageclient.EndpointTypeBlob)
	if err != nil {
		return fmt.Errorf("determining Blob endpoint: %+v", err)
	}

	// Parse the blob endpoint as a data plane account ID
	accountDpId, err := accounts.ParseAccountID(*endpoint, storageclient.From(meta).StorageDomainSuffix)
	if err != nil {
		return err
	}

	d.Set("url", containers.NewContainerID(*accountDpId, id.ContainerName).ID())

	d.SetId(id.ID())

	return nil
}
