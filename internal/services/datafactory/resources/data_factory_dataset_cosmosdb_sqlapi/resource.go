// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_dataset_cosmosdb_sqlapi

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an Azure Cosmos DB SQL API Dataset inside an Azure Data Factory.",
		Create:      resourceDataFactoryDatasetCosmosDbSQLAPICreateUpdate,
		Read:        resourceDataFactoryDatasetCosmosDbSQLAPIRead,
		Update:      resourceDataFactoryDatasetCosmosDbSQLAPICreateUpdate,
		Delete:      resourceDataFactoryDatasetCosmosDbSQLAPIDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.DataSetID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(dataFactoryDatasetCosmosdbSqlapiSchema),
	}
}
