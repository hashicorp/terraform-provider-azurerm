// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_app_cosmosdb_association

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/appplatform/2024-01-01-preview/appplatform"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	cosmosValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func springCloudAppCosmosdbAssociationSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Spring Cloud Application Association.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SpringCloudAppAssociationName,
		},

		"spring_cloud_app_id": {
			Description:  "The ID of the Spring Cloud Application where this Association is created.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(appplatform.ParseAppIDInsensitively),
		},

		"cosmosdb_account_id": {
			Description:  "The ID of the CosmosDB Account.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: openapis.ValidateDatabaseAccountID,
		},

		"api_type": {
			Description: "The API type which should be used when connecting to the CosmosDB Account.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				springCloudAppCosmosDbAssociationAPITypeCassandra,
				springCloudAppCosmosDbAssociationAPITypeGremlin,
				springCloudAppCosmosDbAssociationAPITypeMongo,
				springCloudAppCosmosDbAssociationAPITypeSql,
				springCloudAppCosmosDbAssociationAPITypeTable,
			}, false),
		},

		"cosmosdb_access_key": {
			Description:  "The CosmosDB Account access key.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"cosmosdb_cassandra_keyspace_name": {
			Description:   "The name of the Cassandra Keyspace which the Spring Cloud App should be associated with. Should only be set when `api_type` is `cassandra`.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  cosmosValidate.CosmosEntityName,
			ConflictsWith: []string{"cosmosdb_gremlin_database_name", "cosmosdb_gremlin_graph_name", "cosmosdb_mongo_database_name", "cosmosdb_sql_database_name"},
		},

		"cosmosdb_gremlin_database_name": {
			Description:   "The name of the Gremlin Database which the Spring Cloud App should be associated with. Should only be set when `api_type` is `gremlin`.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  cosmosValidate.CosmosEntityName,
			RequiredWith:  []string{"cosmosdb_gremlin_graph_name"},
			ConflictsWith: []string{"cosmosdb_cassandra_keyspace_name", "cosmosdb_mongo_database_name", "cosmosdb_sql_database_name"},
		},

		"cosmosdb_gremlin_graph_name": {
			Description:   "The name of the Gremlin Graph which the Spring Cloud App should be associated with. Should only be set when `api_type` is `gremlin`.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  cosmosValidate.CosmosEntityName,
			RequiredWith:  []string{"cosmosdb_gremlin_database_name"},
			ConflictsWith: []string{"cosmosdb_cassandra_keyspace_name", "cosmosdb_mongo_database_name", "cosmosdb_sql_database_name"},
		},

		"cosmosdb_mongo_database_name": {
			Description:   "The name of the Mongo Database which the Spring Cloud App should be associated with. Should only be set when `api_type` is `mongo`.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  cosmosValidate.CosmosEntityName,
			ConflictsWith: []string{"cosmosdb_cassandra_keyspace_name", "cosmosdb_gremlin_database_name", "cosmosdb_gremlin_graph_name", "cosmosdb_sql_database_name"},
		},

		"cosmosdb_sql_database_name": {
			Description:   "The name of the SQL Database which the Spring Cloud App should be associated with. Should only be set when `api_type` is `sql`.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  cosmosValidate.CosmosEntityName,
			ConflictsWith: []string{"cosmosdb_cassandra_keyspace_name", "cosmosdb_gremlin_database_name", "cosmosdb_gremlin_graph_name", "cosmosdb_mongo_database_name"},
		},
	}
}
