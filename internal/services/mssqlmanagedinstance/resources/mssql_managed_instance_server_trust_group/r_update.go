// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/servertrustgroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
)

func (Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ServerTrustGroupsClient

			id, err := servertrustgroups.ParseServerTrustGroupID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var model MsSqlManagedInstanceServerTrustGroupModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", *id)
			}

			if existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `properties` was nil", *id)
			}

			payload := existing.Model

			if metadata.ResourceData.HasChange("managed_instance_ids") {
				payload.Properties.GroupMembers = expandGroupMembers(model.ManagedInstanceIds)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, *payload); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}
