// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_sql_role_definition

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/rbacs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Cosmos DB SQL Role Definition.",
		Read:        dataSourceCosmosDbSQLRoleDefinitionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"resource_group_name": commonschema.ResourceGroupName(),

				"account_name": {
					Description:  "The name of the Cosmos DB Account.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.CosmosAccountName,
				},

				"role_definition_id": {
					Description:  "The GUID as the name of the Cosmos DB SQL Role Definition.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.IsUUID,
				},

				"name": {
					Description: "The role name of the Cosmos DB SQL Role Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"type": {
					Description: "The type of the Cosmos DB SQL Role Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"assignable_scopes": {
					Description: "A list of fully qualified scopes at or below which Role Assignments may be created using this Cosmos DB SQL Role Definition.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"permissions": {
					Type:     pluginsdk.TypeSet,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"data_actions": {
								Description: "A list of data actions that are allowed for the Cosmos DB SQL Role Definition.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceCosmosDbSQLRoleDefinitionRead(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).RbacsClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := rbacs.NewSqlRoleDefinitionID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("role_definition_id").(string))

	resp, err := client.SqlResourcesGetSqlRoleDefinition(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("role_definition_id", id.RoleDefinitionId)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("account_name", id.DatabaseAccountName)

	if resp.Model != nil {
		if props := resp.Model.Properties; props != nil {
			d.Set("assignable_scopes", pluginsdk.FlattenSlice(props.AssignableScopes))
			d.Set("name", props.RoleName)
			d.Set("type", pointer.FromEnum(props.Type))

			if err := d.Set("permissions", flattenSqlRoleDefinitionPermissions(props.Permissions)); err != nil {
				return fmt.Errorf("setting `permissions`: %+v", err)
			}
		}
	}

	return nil
}
