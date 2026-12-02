// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_mongo_collection

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/cosmosdb"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbMongoCollectionUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).CosmosDBClient
	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	id, err := cosmosdb.ParseMongodbDatabaseCollectionID(d.Id())
	if err != nil {
		return err
	}

	existing, err := client.MongoDBResourcesGetMongoDBCollection(ctx, *id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %w", id, err)
	}

	if existing.Model == nil {
		return fmt.Errorf("retrieving %s: model was nil", id)
	}

	if existing.Model.Properties == nil {
		return fmt.Errorf("retrieving %s: properties was nil", id)
	}

	if existing.Model.Properties.Resource == nil {
		return fmt.Errorf("retrieving %s: resource was nil", id)
	}

	db := cosmosdb.MongoDBCollectionCreateUpdateParameters{
		Properties: cosmosdb.MongoDBCollectionCreateUpdateProperties{
			Resource: cosmosdb.MongoDBCollectionResource{
				Id:       id.CollectionName,
				Indexes:  existing.Model.Properties.Resource.Indexes,
				ShardKey: existing.Model.Properties.Resource.ShardKey,
			},
			Options: &cosmosdb.CreateUpdateOptions{},
		},
	}

	if d.HasChanges("default_ttl_seconds", "index") {
		var ttl *int
		if v, ok := d.GetOk("default_ttl_seconds"); ok {
			ttl = pointer.To(v.(int))
		}

		indexes, hasIdKey := expandCosmosMongoCollectionIndex(d.Get("index").(*pluginsdk.Set).List(), ttl)
		if !hasIdKey {
			return errors.New("index with '_id' key is required")
		}
		db.Properties.Resource.Indexes = indexes
	}

	if d.HasChange("analytical_storage_ttl") {
		if analyticalStorageTTL, ok := d.GetOk("analytical_storage_ttl"); ok {
			db.Properties.Resource.AnalyticalStorageTtl = pointer.To(int64(analyticalStorageTTL.(int)))
		}
	}

	if err := client.MongoDBResourcesCreateUpdateMongoDBCollectionThenPoll(ctx, *id, db); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	if common.HasThroughputChange(d) {
		throughputResp, err := client.MongoDBResourcesGetMongoDBCollectionThroughput(ctx, *id)
		if err != nil && !response.WasNotFound(throughputResp.HttpResponse) {
			return fmt.Errorf("retrieving Throughput for %s: %+v", id, err)
		}

		desiredMode := common.DesiredThroughputMode(d)
		currentMode := common.CurrentThroughputMode(pointer.From(throughputResp.Model))
		migrated := false

		if common.ThroughputMigrationRequired(currentMode, desiredMode) {
			switch desiredMode {
			case common.ThroughputModeAutoscale:
				if err := client.MongoDBResourcesMigrateMongoDBCollectionToAutoscaleThenPoll(ctx, *id); err != nil {
					return fmt.Errorf("migrating %s to autoscale throughput: %+v", id, err)
				}
			case common.ThroughputModeManual:
				if err := client.MongoDBResourcesMigrateMongoDBCollectionToManualThroughputThenPoll(ctx, *id); err != nil {
					return fmt.Errorf("migrating %s to manual throughput: %+v", id, err)
				}
			}
			migrated = true

			// the migration APIs accept no request body and assign a system-determined value, so the
			// result has to be read back to determine whether the configured value still needs applying
			throughputResp, err = client.MongoDBResourcesGetMongoDBCollectionThroughput(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving Throughput for %s: %+v", id, err)
			}

			if common.ThroughputValueMatchesConfig(d, pointer.From(throughputResp.Model)) {
				return resourceCosmosDbMongoCollectionRead(d, meta)
			}
		}

		if err := client.MongoDBResourcesUpdateMongoDBCollectionThroughputThenPoll(ctx, *id, common.ExpandCosmosDBThroughputSettingsUpdateParameters(d)); err != nil {
			if migrated {
				return fmt.Errorf("setting Throughput for %s after migrating it to %s throughput: %+v", id, desiredMode, err)
			}

			return fmt.Errorf("setting Throughput for %s: %+v - if the collection has not been created with an initial throughput, you cannot configure it later", id, err)
		}
	}

	return resourceCosmosDbMongoCollectionRead(d, meta)
}
