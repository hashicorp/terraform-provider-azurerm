// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_database

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/cosmosdb"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing CosmosDB SQL Database.",
		Read:        dataSourceCosmosDbSQLDatabaseRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Cosmos DB SQL Database.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.CosmosEntityName,
				},

				"resource_group_name": commonschema.ResourceGroupName(),

				"account_name": {
					Description:  "The name of the Cosmos DB SQL Database to create the table within.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.CosmosAccountName,
				},

				"throughput": {
					Description: "The throughput of SQL database (RU/s).",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"autoscale_settings": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"max_throughput": {
								Description: "The maximum throughput of the SQL database (RU/s).",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceCosmosDbSQLDatabaseRead(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).CosmosDBClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := cosmosdb.NewSqlDatabaseID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("name").(string))

	resp, err := client.SqlResourcesGetSqlDatabase(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("account_name", id.DatabaseAccountName)
	d.Set("name", id.SqlDatabaseName)

	databaseAccountID := cosmosdb.NewDatabaseAccountID(id.SubscriptionId, id.ResourceGroupName, id.DatabaseAccountName)
	accResp, err := client.DatabaseAccountsGet(ctx, databaseAccountID)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", databaseAccountID, err)
	}

	// if the cosmos account is serverless calling the get throughput api would yield an error
	if !helpers.IsServerlessCapacityMode(accResp.Model) {
		throughputResp, err := client.SqlResourcesGetSqlDatabaseThroughput(ctx, id)
		if err != nil {
			if !response.WasNotFound(throughputResp.HttpResponse) {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			} else {
				d.Set("throughput", nil)
				d.Set("autoscale_settings", nil)
			}
		} else {
			common.SetResourceDataThroughputFromResponse(pointer.From(throughputResp.Model), d)
		}
	}

	return nil
}
