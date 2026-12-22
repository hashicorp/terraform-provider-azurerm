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
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sreagentsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sreagents/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := sreagentsclient.From(metadata.Client).ConnectorsClient

			id, err := agentsconnectors.ParseConnectorID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			// The standard GET response omits the data source connection string.
			resp, err := client.ListSecrets(ctx, *id)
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

func (Resource) flatten(metadata sdk.ResourceMetaData, id *agentsconnectors.ConnectorId, input *agentsconnectors.AgentConnectorWithSecrets) error {
	var config SREAgentConnectorModel
	if err := metadata.Decode(&config); err != nil {
		return fmt.Errorf("decoding: %+v", err)
	}

	state := SREAgentConnectorModel{
		Name:       id.ConnectorName,
		SREAgentID: agentsconnectors.NewAgentID(id.SubscriptionId, id.ResourceGroupName, id.AgentName).ID(),
	}

	if config.ExtendedPropertiesJSON != "" {
		state.ExtendedPropertiesJSON = "{}"
	}

	if model := input; model != nil {
		if props := model.Properties; props != nil {
			state.DataConnectorType = pointer.From(props.DataConnectorType)
			state.DataSource = pointer.From(props.DataSource)

			if identity := pointer.From(props.Identity); identity != "" {
				parsed, err := commonids.ParseUserAssignedIdentityIDInsensitively(identity)
				if err != nil {
					return err
				}
				state.UserAssignedIdentityID = parsed.ID()
			}

			if props.ExtendedProperties != nil && len(*props.ExtendedProperties) > 0 {
				extendedProperties, err := json.Marshal(*props.ExtendedProperties)
				if err != nil {
					return fmt.Errorf("marshalling `extended_properties_json`: %+v", err)
				}
				state.ExtendedPropertiesJSON = string(extendedProperties)
			}
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
