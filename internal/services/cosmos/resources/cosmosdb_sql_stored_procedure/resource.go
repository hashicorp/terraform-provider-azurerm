// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_stored_procedure

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a SQL Stored Procedure within a Cosmos DB Account SQL Database.",
		Create:      resourceCosmosDbSQLStoredProcedureCreate,
		Read:        resourceCosmosDbSQLStoredProcedureRead,
		Update:      resourceCosmosDbSQLStoredProcedureUpdate,
		Delete:      resourceCosmosDbSQLStoredProcedureDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := openapis.ParseStoredProcedureID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: cosmosdbSqlStoredProcedureSchema(),
	}
}
