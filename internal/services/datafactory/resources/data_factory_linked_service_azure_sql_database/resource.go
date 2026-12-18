// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/resources/data_factory_linked_service_azure_sql_database/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const linkedServiceTypeAzureSqlDatabase = "AzureSqlDatabase"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Linked Service (connection) between Azure SQL Database and Azure Data Factory.",
		Create:      resourceDataFactoryLinkedServiceAzureSQLDatabaseCreate,
		Read:        resourceDataFactoryLinkedServiceAzureSQLDatabaseRead,
		Update:      resourceDataFactoryLinkedServiceAzureSQLDatabaseUpdate,
		Delete:      resourceDataFactoryLinkedServiceAzureSQLDatabaseDelete,

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.V0ToV1{},
		}),

		Importer: pluginsdk.ImporterValidatingResourceIdThen(func(id string) error {
			_, err := linkedservices.ParseLinkedServiceID(id)
			return err
		}, helpers.ImportDataFactoryLinkedServiceOfType(linkedServiceTypeAzureSqlDatabase)),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(dataFactoryLinkedServiceAzureSqlDatabaseSchema),
	}
}
