// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_job_private_endpoint

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/jobprivateendpoints"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).JobPrivateEndpointsClient

			var model MsSqlJobPrivateEndpointResourceModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			jobAgentId, err := jobprivateendpoints.ParseJobAgentID(model.JobAgentId)
			if err != nil {
				return err
			}

			targetServerId, err := commonids.ParseSqlServerID(model.TargetServerId)
			if err != nil {
				return err
			}

			id := jobprivateendpoints.NewPrivateEndpointID(
				jobAgentId.SubscriptionId,
				jobAgentId.ResourceGroupName,
				jobAgentId.ServerName,
				jobAgentId.JobAgentName,
				model.Name,
			)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			parameters := jobprivateendpoints.JobPrivateEndpoint{
				Properties: pointer.To(jobprivateendpoints.JobPrivateEndpointProperties{
					TargetServerAzureResourceId: targetServerId.ID(),
				}),
			}

			// CreateOrUpdateThenPoll cannot be used here because the LRO remains `InProgress` until the
			// private endpoint connection is manually approved, use a custom poller instead.
			// Tracked by https://github.com/Azure/azure-rest-api-specs/issues/48803
			resp, err := client.CreateOrUpdate(ctx, id, parameters)
			if err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			if callback := metadata.SetIDAndIdentityCallback(&id); callback != nil {
				if err := callback(); err != nil {
					return fmt.Errorf("persisting ID and identity for %s: %+v", id, err)
				}
			}

			asyncOperationURL := ""
			if resp.HttpResponse != nil {
				asyncOperationURL = resp.HttpResponse.Header.Get("Azure-AsyncOperation")
			}

			pollerType := custompollers.NewMssqlJobPrivateEndpointCreatePoller(
				client,
				id,
				asyncOperationURL,
			)
			poller := pollers.NewPoller(pollerType, 10*time.Second, pollers.DefaultNumberOfDroppedConnectionsToAllow)
			if err := poller.PollUntilDone(ctx); err != nil {
				return fmt.Errorf("waiting for creation of %s: %+v", id, err)
			}

			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return err
			}

			return nil
		},
	}
}
