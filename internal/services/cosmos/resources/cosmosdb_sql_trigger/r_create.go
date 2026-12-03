// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_trigger

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbSQLTriggerCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).OpenapisClient

	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	containerId, err := openapis.ParseContainerID(d.Get("container_id").(string))
	if err != nil {
		return err
	}

	id := openapis.NewTriggerID(account.From(meta).SubscriptionId, containerId.ResourceGroupName, containerId.DatabaseAccountName, containerId.SqlDatabaseName, containerId.ContainerName, d.Get("name").(string))

	if d.IsNewResource() {
		if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
			existing, err := client.SqlResourcesGetSqlTrigger(ctx, id)
			if !response.WasNotFound(existing.HttpResponse) {
				if err != nil {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				return tf.ImportAsExistsError("azurerm_cosmosdb_sql_trigger", id.ID())
			}
		}
	}

	createUpdateSqlTriggerParameters := openapis.SqlTriggerCreateUpdateParameters{
		Properties: openapis.SqlTriggerCreateUpdateProperties{
			Resource: openapis.SqlTriggerResource{
				Id:               id.TriggerName,
				Body:             pointer.To(d.Get("body").(string)),
				TriggerType:      pointer.ToEnum[openapis.TriggerType](d.Get("type").(string)),
				TriggerOperation: pointer.ToEnum[openapis.TriggerOperation](d.Get("operation").(string)),
			},
			Options: &openapis.CreateUpdateOptions{},
		},
	}

	if d.IsNewResource() {
		if err := client.SqlResourcesCreateUpdateSqlTriggerCallbackThenPoll(ctx, id, createUpdateSqlTriggerParameters, sdk.SetIDCallback(meta, &id, d)); err != nil {
			return fmt.Errorf("creating %s: %+v", id, err)
		}
		d.SetId(id.ID())
	} else {
		if err := client.SqlResourcesCreateUpdateSqlTriggerThenPoll(ctx, id, createUpdateSqlTriggerParameters); err != nil {
			return fmt.Errorf("updating %s: %+v", id, err)
		}
	}

	return resourceCosmosDbSQLTriggerRead(d, meta)
}
