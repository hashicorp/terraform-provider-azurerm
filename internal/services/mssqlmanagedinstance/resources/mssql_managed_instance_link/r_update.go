// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedInstanceDistributedAvailabilityGroupsClient

			id, err := distributedavailabilitygroups.ParseDistributedAvailabilityGroupID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var model MsSqlManagedInstanceLinkModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			if metadata.ResourceData.HasChange("replication_mode") {
				payload := distributedavailabilitygroups.DistributedAvailabilityGroup{
					Properties: &distributedavailabilitygroups.DistributedAvailabilityGroupProperties{
						ReplicationMode: pointer.ToEnum[distributedavailabilitygroups.ReplicationModeType](model.ReplicationMode),
					},
				}

				// PATCH is used here because the service only supports changing the replication mode of an existing
				// Distributed Availability Group through the Update (PATCH) operation, the PUT operation creates the link.
				// `replication_mode` always has a value (it defaults to `Async`), so removing it from the config still sends a value.
				if err := client.UpdateThenPoll(ctx, *id, payload); err != nil {
					return fmt.Errorf("updating %s: %+v", id, err)
				}
			}

			return nil
		},
	}
}
