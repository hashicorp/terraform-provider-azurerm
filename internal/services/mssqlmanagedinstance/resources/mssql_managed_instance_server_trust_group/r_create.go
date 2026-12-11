// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/servertrustgroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ServerTrustGroupsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var model MsSqlManagedInstanceServerTrustGroupModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := servertrustgroups.NewServerTrustGroupID(subscriptionId, model.ResourceGroupName, location.Normalize(model.Location), model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			payload := servertrustgroups.ServerTrustGroup{
				Properties: &servertrustgroups.ServerTrustGroupProperties{
					GroupMembers: expandGroupMembers(model.ManagedInstanceIds),
					TrustScopes:  expandTrustScopes(model.TrustScopes),
				},
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}

func expandGroupMembers(input []string) []servertrustgroups.ServerInfo {
	output := make([]servertrustgroups.ServerInfo, 0, len(input))
	for _, v := range input {
		output = append(output, servertrustgroups.ServerInfo{
			ServerId: v,
		})
	}

	return output
}

func expandTrustScopes(input []string) []servertrustgroups.ServerTrustGroupPropertiesTrustScopesItem {
	output := make([]servertrustgroups.ServerTrustGroupPropertiesTrustScopesItem, 0, len(input))
	for _, v := range input {
		output = append(output, servertrustgroups.ServerTrustGroupPropertiesTrustScopesItem(v))
	}

	return output
}
