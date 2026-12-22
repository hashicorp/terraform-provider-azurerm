// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sreagentsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sreagents/client"
)

func (Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := sreagentsclient.From(metadata.Client).ConnectorsClient

			id, err := agentsconnectors.ParseConnectorID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config SREAgentConnectorModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.ListSecrets(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}
			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}
			if existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `properties` was nil", id)
			}

			props := existing.Model.Properties
			param := agentsconnectors.AgentConnector{
				Properties: &agentsconnectors.AgentConnectorProperties{
					DataConnectorType:  props.DataConnectorType,
					ExtendedProperties: props.ExtendedProperties,
					Identity:           props.Identity,
				},
			}

			if metadata.ResourceData.HasChange("data_source") {
				param.Properties.DataSource = pointer.To(config.DataSource)
			}

			if metadata.ResourceData.HasChange("user_assigned_identity_id") {
				param.Properties.Identity = nil
				if config.UserAssignedIdentityID != "" {
					param.Properties.Identity = pointer.To(config.UserAssignedIdentityID)
				}
			}

			if metadata.ResourceData.HasChange("extended_properties_json") {
				extendedProperties := make(map[string]any)
				if config.ExtendedPropertiesJSON != "" {
					if err := json.Unmarshal([]byte(config.ExtendedPropertiesJSON), &extendedProperties); err != nil {
						return fmt.Errorf("unmarshalling `extended_properties_json`: %+v", err)
					}
				}
				param.Properties.ExtendedProperties = pointer.To(extendedProperties)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, param); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
