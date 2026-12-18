// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_mongo_collection

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/cosmosdb"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbMongoCollectionCreate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).CosmosDBClient

	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	id := cosmosdb.NewMongodbDatabaseCollectionID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("database_name").(string), d.Get("name").(string))

	if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		existing, err := client.MongoDBResourcesGetMongoDBCollection(ctx, id)
		if !response.WasNotFound(existing.HttpResponse) {
			if err != nil {
				return fmt.Errorf("checking for presence of %s: %+v", id, err)
			}
			return tf.ImportAsExistsError("azurerm_cosmosdb_mongo_collection", id.ID())
		}
	}

	var ttl *int
	if v, ok := d.GetOk("default_ttl_seconds"); ok {
		ttl = pointer.To(v.(int))
	}

	indexes, hasUniqueIdKey := expandCosmosMongoCollectionIndex(d.Get("index").(*pluginsdk.Set).List(), ttl)
	if !hasUniqueIdKey {
		return errors.New("index with '_id' key and 'unique' property set to true is required")
	}

	db := cosmosdb.MongoDBCollectionCreateUpdateParameters{
		Properties: cosmosdb.MongoDBCollectionCreateUpdateProperties{
			Resource: cosmosdb.MongoDBCollectionResource{
				Id:      id.CollectionName,
				Indexes: indexes,
			},
			Options: &cosmosdb.CreateUpdateOptions{},
		},
	}

	if analyticalStorageTTL, ok := d.GetOk("analytical_storage_ttl"); ok {
		db.Properties.Resource.AnalyticalStorageTtl = pointer.To(int64(analyticalStorageTTL.(int)))
	}

	if throughput, hasThroughput := d.GetOk("throughput"); hasThroughput {
		if throughput != 0 {
			db.Properties.Options.Throughput = common.ConvertThroughputFromResourceData(throughput)
		}
	}

	if _, hasAutoscaleSettings := d.GetOk("autoscale_settings"); hasAutoscaleSettings {
		db.Properties.Options.AutoScaleSettings = common.ExpandCosmosDbAutoscaleSettings(d)
	}

	if shardKey := d.Get("shard_key").(string); shardKey != "" {
		db.Properties.Resource.ShardKey = pointer.To(map[string]string{
			shardKey: "Hash", // looks like only hash is supported for now
		})
	}

	if err := client.MongoDBResourcesCreateUpdateMongoDBCollectionCallbackThenPoll(ctx, id, db, sdk.SetIDCallback(meta, &id, d)); err != nil {
		return fmt.Errorf("creating %s: %+v", id, err)
	}

	d.SetId(id.ID())

	return resourceCosmosDbMongoCollectionRead(d, meta)
}

func expandCosmosMongoCollectionIndex(indexes []any, defaultTtl *int) (*[]cosmosdb.MongoIndex, bool) {
	results := make([]cosmosdb.MongoIndex, 0)

	hasUniqueIdKey := false

	if len(indexes) != 0 {
		for _, v := range indexes {
			index := v.(map[string]any)
			keys := index["keys"].([]any)
			unique := pointer.To(index["unique"].(bool))

			for _, key := range keys {
				if strings.EqualFold("_id", key.(string)) && index["unique"] == true {
					hasUniqueIdKey = true

					// The index `_id` is unique by default and API rejects requests that contain value for 'unique'
					// property. This property needs to be manually removed to avoid getting "The field 'unique' is
					// not valid for _id index specification." message.
					unique = nil
				}
			}

			results = append(results, cosmosdb.MongoIndex{
				Key: &cosmosdb.MongoIndexKeys{
					Keys: pluginsdk.ExpandStringSlice(index["keys"].([]any)),
				},
				Options: &cosmosdb.MongoIndexOptions{
					Unique: unique,
				},
			})
		}
	}

	if defaultTtl != nil {
		results = append(results, cosmosdb.MongoIndex{
			Key: &cosmosdb.MongoIndexKeys{
				Keys: &[]string{"_ts"},
			},
			Options: &cosmosdb.MongoIndexOptions{
				ExpireAfterSeconds: pointer.To(int64(*defaultTtl)),
			},
		})
	}

	return &results, hasUniqueIdKey
}
