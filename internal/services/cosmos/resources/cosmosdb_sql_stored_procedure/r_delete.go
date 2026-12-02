// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_stored_procedure

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbSQLStoredProcedureDelete(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).OpenapisClient

	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := openapis.ParseStoredProcedureID(d.Id())
	if err != nil {
		return err
	}

	if err := client.SqlResourcesDeleteSqlStoredProcedureThenPoll(ctx, *id); err != nil {
		return fmt.Errorf("deleting %s: %+v", id, err)
	}

	return nil
}
