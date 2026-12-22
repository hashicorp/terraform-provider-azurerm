// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sreagentsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sreagents/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := sreagentsclient.From(metadata.Client).ConnectorsClient

			var config SREAgentConnectorModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			agentID, err := agentsconnectors.ParseAgentID(config.SREAgentID)
			if err != nil {
				return err
			}
			id := agentsconnectors.NewConnectorID(agentID.SubscriptionId, agentID.ResourceGroupName, agentID.AgentName, config.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			param := agentsconnectors.AgentConnector{
				Properties: &agentsconnectors.AgentConnectorProperties{
					DataConnectorType: pointer.To(config.DataConnectorType),
					DataSource:        pointer.To(config.DataSource),
				},
			}

			if config.UserAssignedIdentityID != "" {
				param.Properties.Identity = pointer.To(config.UserAssignedIdentityID)
			}

			if config.ExtendedPropertiesJSON != "" {
				var extendedProperties map[string]any
				if err := json.Unmarshal([]byte(config.ExtendedPropertiesJSON), &extendedProperties); err != nil {
					return fmt.Errorf("unmarshalling `extended_properties_json`: %+v", err)
				}
				param.Properties.ExtendedProperties = pointer.To(extendedProperties)
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
