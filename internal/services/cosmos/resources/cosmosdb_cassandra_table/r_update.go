// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_cassandra_table

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/cosmosdb"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbCassandraTableUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).CosmosDBClient

	ctx, cancel := timeouts.ForUpdate(meta, d)
	defer cancel()

	id, err := cosmosdb.ParseCassandraKeyspaceTableID(d.Id())
	if err != nil {
		return err
	}

	existing, err := client.CassandraResourcesGetCassandraTable(ctx, *id)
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

	table := cosmosdb.CassandraTableCreateUpdateParameters{
		Properties: cosmosdb.CassandraTableCreateUpdateProperties{
			Resource: cosmosdb.CassandraTableResource{
				Id:         id.TableName,
				Schema:     existing.Model.Properties.Resource.Schema,
				DefaultTtl: existing.Model.Properties.Resource.DefaultTtl,
			},
			Options: &cosmosdb.CreateUpdateOptions{},
		},
	}

	if d.HasChange("default_ttl") {
		table.Properties.Resource.DefaultTtl = pointer.To(int64(d.Get("default_ttl").(int)))

		if err := client.CassandraResourcesCreateUpdateCassandraTableThenPoll(ctx, *id, table); err != nil {
			return fmt.Errorf("updating %s: %+v", *id, err)
		}
	}

	if common.HasThroughputChange(d) {
		throughputResp, err := client.CassandraResourcesGetCassandraTableThroughput(ctx, *id)
		if err != nil && !response.WasNotFound(throughputResp.HttpResponse) {
			return fmt.Errorf("retrieving Throughput for %s: %+v", id, err)
		}

		desiredMode := common.DesiredThroughputMode(d)
		currentMode := common.CurrentThroughputMode(pointer.From(throughputResp.Model))
		migrated := false

		if common.ThroughputMigrationRequired(currentMode, desiredMode) {
			switch desiredMode {
			case common.ThroughputModeAutoscale:
				if err := client.CassandraResourcesMigrateCassandraTableToAutoscaleThenPoll(ctx, *id); err != nil {
					return fmt.Errorf("migrating %s to autoscale throughput: %+v", id, err)
				}
			case common.ThroughputModeManual:
				if err := client.CassandraResourcesMigrateCassandraTableToManualThroughputThenPoll(ctx, *id); err != nil {
					return fmt.Errorf("migrating %s to manual throughput: %+v", id, err)
				}
			}
			migrated = true

			// the migration APIs accept no request body and assign a system-determined value, so the
			// result has to be read back to determine whether the configured value still needs applying
			throughputResp, err = client.CassandraResourcesGetCassandraTableThroughput(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving Throughput for %s: %+v", id, err)
			}

			if common.ThroughputValueMatchesConfig(d, pointer.From(throughputResp.Model)) {
				return resourceCosmosDbCassandraTableRead(d, meta)
			}
		}

		if err := client.CassandraResourcesUpdateCassandraTableThroughputThenPoll(ctx, *id, common.ExpandCosmosDBThroughputSettingsUpdateParameters(d)); err != nil {
			if migrated {
				return fmt.Errorf("setting Throughput for %s after migrating it to %s throughput: %+v", id, desiredMode, err)
			}

			return fmt.Errorf("setting Throughput for %s: %+v - If the collection has not been created with an initial throughput, you cannot configure it later", id, err)
		}
	}

	return resourceCosmosDbCassandraTableRead(d, meta)
}
