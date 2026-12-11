// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kusto_eventgrid_data_connection

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/kusto/2024-04-13/dataconnections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/kusto/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/kusto/resources/kusto_eventgrid_data_connection/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Kusto (also known as Azure Data Explorer) Event Grid Data Connection.",
		Create:      resourceKustoEventGridDataConnectionCreateUpdate,
		Update:      resourceKustoEventGridDataConnectionCreateUpdate,
		Read:        resourceKustoEventGridDataConnectionRead,
		Delete:      resourceKustoEventGridDataConnectionDelete,

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.KustoDatabaseDataConnectionEventGridV0ToV1{},
		}),

		Importer: pluginsdk.ImporterValidatingResourceIdThen(func(id string) error {
			_, err := dataconnections.ParseDataConnectionID(id)
			return err
		}, helpers.ImportDataConnection("EventGrid")),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(60 * time.Minute),
			Update: pluginsdk.DefaultTimeout(60 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(60 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(kustoEventgridDataConnectionSchema),
	}
}
