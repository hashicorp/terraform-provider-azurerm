// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_function

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbSQLFunctionUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).OpenapisClient

	ctx, cancel := timeouts.ForUpdate(meta, d)
	defer cancel()

	id, err := openapis.ParseUserDefinedFunctionID(d.Id())
	if err != nil {
		return err
	}

	if _, err := client.SqlResourcesGetSqlUserDefinedFunction(ctx, *id); err != nil {
		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	payload := openapis.SqlUserDefinedFunctionCreateUpdateParameters{
		Properties: openapis.SqlUserDefinedFunctionCreateUpdateProperties{
			Resource: openapis.SqlUserDefinedFunctionResource{
				Id:   id.UserDefinedFunctionName,
				Body: pointer.To(d.Get("body").(string)),
			},
			Options: &openapis.CreateUpdateOptions{},
		},
	}

	if err := client.SqlResourcesCreateUpdateSqlUserDefinedFunctionThenPoll(ctx, *id, payload); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	return resourceCosmosDbSQLFunctionRead(d, meta)
}
