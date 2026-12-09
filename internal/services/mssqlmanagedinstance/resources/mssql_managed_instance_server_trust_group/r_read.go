// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/servertrustgroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ServerTrustGroupsClient

			id, err := servertrustgroups.ParseServerTrustGroupID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			return r.flatten(metadata, id, resp.Model)
		},
	}
}

func (Resource) flatten(metadata sdk.ResourceMetaData, id *servertrustgroups.ServerTrustGroupId, model *servertrustgroups.ServerTrustGroup) error {
	state := MsSqlManagedInstanceServerTrustGroupModel{
		Name:              id.ServerTrustGroupName,
		ResourceGroupName: id.ResourceGroupName,
		Location:          location.Normalize(id.LocationName),
	}

	if model != nil {
		if props := model.Properties; props != nil {
			managedInstanceIds, err := flattenGroupMembers(props.GroupMembers)
			if err != nil {
				return err
			}
			state.ManagedInstanceIds = managedInstanceIds

			state.TrustScopes = flattenTrustScopes(props.TrustScopes)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenGroupMembers(input []servertrustgroups.ServerInfo) ([]string, error) {
	output := make([]string, 0, len(input))
	for _, member := range input {
		parsedId, err := commonids.ParseSqlManagedInstanceIDInsensitively(member.ServerId)
		if err != nil {
			return nil, err
		}

		output = append(output, parsedId.ID())
	}

	return output, nil
}

func flattenTrustScopes(input []servertrustgroups.ServerTrustGroupPropertiesTrustScopesItem) []string {
	output := make([]string, 0, len(input))
	for _, scope := range input {
		output = append(output, string(scope))
	}

	return output
}
