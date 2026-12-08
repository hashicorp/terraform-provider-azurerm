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
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).JobPrivateEndpointsClient

			id, err := jobprivateendpoints.ParsePrivateEndpointID(metadata.ResourceData.Id())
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

func (Resource) flatten(metadata sdk.ResourceMetaData, id *jobprivateendpoints.PrivateEndpointId, model *jobprivateendpoints.JobPrivateEndpoint) error {
	state := MsSqlJobPrivateEndpointResourceModel{
		Name:       id.PrivateEndpointName,
		JobAgentId: jobprivateendpoints.NewJobAgentID(id.SubscriptionId, id.ResourceGroupName, id.ServerName, id.JobAgentName).ID(),
	}

	if model != nil {
		if props := model.Properties; props != nil {
			if props.TargetServerAzureResourceId != "" {
				targetServerId, err := commonids.ParseSqlServerIDInsensitively(props.TargetServerAzureResourceId)
				if err != nil {
					return err
				}
				state.TargetServerId = targetServerId.ID()
			}

			state.PrivateEndpointId = pointer.From(props.PrivateEndpointId)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
