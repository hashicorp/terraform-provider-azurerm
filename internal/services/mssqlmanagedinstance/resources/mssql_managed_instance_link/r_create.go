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
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedInstanceDistributedAvailabilityGroupsClient

			var model MsSqlManagedInstanceLinkModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			managedInstanceId, err := commonids.ParseSqlManagedInstanceID(model.ManagedInstanceId)
			if err != nil {
				return err
			}

			id := distributedavailabilitygroups.NewDistributedAvailabilityGroupID(managedInstanceId.SubscriptionId, managedInstanceId.ResourceGroupName, managedInstanceId.ManagedInstanceName, model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			parameters := distributedavailabilitygroups.DistributedAvailabilityGroup{
				Properties: &distributedavailabilitygroups.DistributedAvailabilityGroupProperties{
					Databases:                     expandDistributedAvailabilityGroupDatabases(model.DatabaseNames),
					FailoverMode:                  pointer.ToEnum[distributedavailabilitygroups.FailoverModeType](model.FailoverMode),
					InstanceAvailabilityGroupName: pointer.To(model.InstanceAvailabilityGroupName),
					InstanceLinkRole:              pointer.ToEnum[distributedavailabilitygroups.LinkRole](model.InstanceLinkRole),
					PartnerAvailabilityGroupName:  pointer.To(model.PartnerAvailabilityGroupName),
					PartnerEndpoint:               pointer.To(model.PartnerEndpoint),
					SeedingMode:                   pointer.ToEnum[distributedavailabilitygroups.SeedingModeType](model.SeedingMode),
				},
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, parameters, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return err
			}

			if model.ReplicationMode != "" && distributedavailabilitygroups.ReplicationModeType(model.ReplicationMode) != distributedavailabilitygroups.ReplicationModeTypeAsync {
				// The CreateOrUpdate (PUT) operation ignores `replicationMode` and always creates the link in `Async` mode,
				// so a follow-up PATCH is required to apply a non-default replication mode on creation.
				updatePayload := distributedavailabilitygroups.DistributedAvailabilityGroup{
					Properties: &distributedavailabilitygroups.DistributedAvailabilityGroupProperties{
						ReplicationMode: pointer.ToEnum[distributedavailabilitygroups.ReplicationModeType](model.ReplicationMode),
					},
				}

				if err := client.UpdateThenPoll(ctx, id, updatePayload); err != nil {
					return fmt.Errorf("updating replication mode for %s: %+v", id, err)
				}
			}

			return nil
		},
	}
}

func expandDistributedAvailabilityGroupDatabases(input []string) *[]distributedavailabilitygroups.DistributedAvailabilityGroupDatabase {
	result := make([]distributedavailabilitygroups.DistributedAvailabilityGroupDatabase, 0, len(input))
	for _, name := range input {
		result = append(result, distributedavailabilitygroups.DistributedAvailabilityGroupDatabase{
			DatabaseName: pointer.To(name),
		})
	}

	return &result
}
