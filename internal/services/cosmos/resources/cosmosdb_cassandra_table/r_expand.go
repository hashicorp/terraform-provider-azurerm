// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_cassandra_table

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
)

func expandTableSchemaColumns(input []any) *[]openapis.Column {
	columns := make([]openapis.Column, 0)
	for _, col := range input {
		data := col.(map[string]any)
		column := openapis.Column{
			Name: pointer.To(data["name"].(string)),
			Type: pointer.To(data["type"].(string)),
		}
		columns = append(columns, column)
	}

	return &columns
}

func expandTableSchemaPartitionKeys(input []any) *[]openapis.CassandraPartitionKey {
	keys := make([]openapis.CassandraPartitionKey, 0)
	for _, key := range input {
		data := key.(map[string]any)
		k := openapis.CassandraPartitionKey{
			Name: pointer.To(data["name"].(string)),
		}
		keys = append(keys, k)
	}

	return &keys
}

func expandTableSchemaClusterKeys(input []any) *[]openapis.ClusterKey {
	keys := make([]openapis.ClusterKey, 0)
	for _, key := range input {
		data := key.(map[string]any)
		k := openapis.ClusterKey{
			Name:    pointer.To(data["name"].(string)),
			OrderBy: pointer.To(data["order_by"].(string)),
		}
		keys = append(keys, k)
	}

	return &keys
}
