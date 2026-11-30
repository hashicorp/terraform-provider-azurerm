// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_table_entity

import (
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-06-01/tables"
	clientsaccount "github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/accounts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/table/entities"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Table Entity.",
		Read:        dataSourceStorageTableEntityRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"storage_table_id": {
				Description:  "The Storage Table ID where the entity exists.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: tables.ValidateTableID,
			},

			"partition_key": {
				Description:  "The key for the partition where the entity will be retrieved.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},

			"row_key": {
				Description:  "The key for the row where the entity will be retrieved.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},

			"entity": {
				Description: "A map of key/value pairs that describe the entity to be stored in the Storage Table.",
				Type:        pluginsdk.TypeMap,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},
		},
	}
}

func dataSourceStorageTableEntityRead(d *pluginsdk.ResourceData, meta any) error {
	storageClient := storageclient.From(meta)
	ctx, cancel := timeouts.ForRead(clientsaccount.StopContext(meta), d)
	defer cancel()

	partitionKey := d.Get("partition_key").(string)
	rowKey := d.Get("row_key").(string)

	var tableName string
	var accountName string
	var storageTableIdFmtd string
	var account *storageclient.AccountDetails
	var err error

	tableIdRaw, ok := d.GetOk("storage_table_id")
	if !ok || tableIdRaw.(string) == "" {
		return errors.New("`storage_table_id` is required")
	}
	storageTableIdRaw := tableIdRaw.(string)

	storageTableId, err := tables.ParseTableID(storageTableIdRaw)
	if err != nil {
		return err
	}
	storageTableIdFmtd = storageTableId.ID()
	tableName = storageTableId.TableName
	accountName = storageTableId.StorageAccountName
	storageAccountId := commonids.NewStorageAccountID(storageTableId.SubscriptionId, storageTableId.ResourceGroupName, storageTableId.StorageAccountName)
	account, err = storageClient.GetAccount(ctx, storageAccountId)
	if err != nil {
		return fmt.Errorf("retrieving Account %q for Table %q: %v", accountName, tableName, err)
	}

	if account == nil {
		return fmt.Errorf("the parent Storage Account %s was not found", accountName)
	}

	dataPlaneClient, err := storageClient.TableEntityDataPlaneClient(ctx, *account, storageClient.DataPlaneOperationSupportingAnyAuthMethod())
	if err != nil {
		return fmt.Errorf("building Table Entity Client for %s: %+v", account.StorageAccountId, err)
	}

	endpoint, err := account.DataPlaneEndpoint(storageclient.EndpointTypeTable)
	if err != nil {
		return fmt.Errorf("retrieving the table data plane endpoint: %v", err)
	}

	accountId, err := accounts.ParseAccountID(*endpoint, storageClient.StorageDomainSuffix)
	if err != nil {
		return err
	}

	id := entities.NewEntityID(*accountId, tableName, partitionKey, rowKey)

	input := entities.GetEntityInput{
		PartitionKey:  partitionKey,
		RowKey:        rowKey,
		MetaDataLevel: entities.NoMetaData,
	}

	result, err := dataPlaneClient.Get(ctx, tableName, input)
	if err != nil {
		return fmt.Errorf("retrieving %s: %v", id, err)
	}

	d.Set("storage_table_id", storageTableIdFmtd)
	d.Set("partition_key", partitionKey)
	d.Set("row_key", rowKey)

	if err = d.Set("entity", flattenEntity(result.Entity)); err != nil {
		return fmt.Errorf("setting `entity` for %s: %v", id, err)
	}

	d.SetId(id.ID())

	return nil
}
