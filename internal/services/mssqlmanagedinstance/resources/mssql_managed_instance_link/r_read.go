// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedInstanceDistributedAvailabilityGroupsClient

			id, err := distributedavailabilitygroups.ParseDistributedAvailabilityGroupID(metadata.ResourceData.Id())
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

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *distributedavailabilitygroups.DistributedAvailabilityGroupId, model *distributedavailabilitygroups.DistributedAvailabilityGroup) error {
	state := MsSqlManagedInstanceLinkModel{
		Name:              id.DistributedAvailabilityGroupName,
		ManagedInstanceId: commonids.NewSqlManagedInstanceID(id.SubscriptionId, id.ResourceGroupName, id.ManagedInstanceName).ID(),
	}

	if model != nil {
		if props := model.Properties; props != nil {
			state.DatabaseNames = flattenDistributedAvailabilityGroupDatabases(props.Databases)
			state.FailoverMode = pointer.FromEnum(props.FailoverMode)
			state.InstanceAvailabilityGroupName = pointer.From(props.InstanceAvailabilityGroupName)
			state.InstanceLinkRole = pointer.FromEnum(props.InstanceLinkRole)
			state.PartnerAvailabilityGroupName = pointer.From(props.PartnerAvailabilityGroupName)
			state.PartnerEndpoint = pointer.From(props.PartnerEndpoint)
			state.PartnerLinkRole = pointer.FromEnum(props.PartnerLinkRole)
			state.ReplicationMode = pointer.FromEnum(props.ReplicationMode)
			state.SeedingMode = pointer.FromEnum(props.SeedingMode)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenDistributedAvailabilityGroupDatabases(input *[]distributedavailabilitygroups.DistributedAvailabilityGroupDatabase) []string {
	result := make([]string, 0)
	if input == nil {
		return result
	}

	for _, database := range *input {
		if database.DatabaseName != nil {
			result = append(result, *database.DatabaseName)
		}
	}

	return result
}
