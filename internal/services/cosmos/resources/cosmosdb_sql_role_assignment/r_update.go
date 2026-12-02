// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_role_assignment

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCosmosDbSQLRoleAssignmentUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).OpenapisClient

	ctx, cancel := timeouts.ForUpdate(meta, d)
	defer cancel()

	id, err := openapis.ParseSqlRoleAssignmentID(d.Id())
	if err != nil {
		return err
	}

	locks.ByName(id.DatabaseAccountName, CosmosDbAccountResourceName)
	defer locks.UnlockByName(id.DatabaseAccountName, CosmosDbAccountResourceName)

	parameters := openapis.SqlRoleAssignmentCreateUpdateParameters{
		Properties: &openapis.SqlRoleAssignmentResource{
			PrincipalId:      pointer.To(d.Get("principal_id").(string)),
			RoleDefinitionId: pointer.To(d.Get("role_definition_id").(string)),
			Scope:            pointer.To(d.Get("scope").(string)),
		},
	}

	if err := client.SqlResourcesCreateUpdateSqlRoleAssignmentThenPoll(ctx, *id, parameters); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	return resourceCosmosDbSQLRoleAssignmentRead(d, meta)
}
