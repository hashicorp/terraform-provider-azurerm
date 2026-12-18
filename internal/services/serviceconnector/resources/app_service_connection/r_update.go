// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_connection

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicelinker/2024-04-01/servicelinker"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	serviceconnectorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/serviceconnector/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/serviceconnector/helpers"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := serviceconnectorclient.From(metadata.Client).ServiceLinkerClient
			id, err := servicelinker.ParseScopedLinkerID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var state AppServiceConnectorResourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding %+v", err)
			}

			existing, err := client.LinkerGet(ctx, *id)
			if err != nil {
				return fmt.Errorf("checking for presence of existing %s: %+v", *id, err)
			}
			linkerProps := existing.Model.Properties
			d := metadata.ResourceData

			linkerProps.TargetService = servicelinker.AzureResource{
				Id: pointer.To(state.TargetResourceId),
			}
			if d.HasChange("client_type") {
				linkerProps.ClientType = pointer.ToEnum[servicelinker.ClientType](state.ClientType)
			}

			if d.HasChange("vnet_solution") {
				vnetSolution := servicelinker.VNetSolution{
					Type: pointer.ToEnum[servicelinker.VNetSolutionType](state.VnetSolution),
				}
				linkerProps.VNetSolution = pointer.To(vnetSolution)
			}

			if d.HasChange("secret_store") {
				linkerProps.SecretStore = pointer.To(servicelinker.SecretStore{KeyVaultId: helpers.ExpandSecretStore(state.SecretStore).KeyVaultId})
			}

			if d.HasChange("authentication") {
				authInfo, err := helpers.ExpandServiceConnectorAuthInfoForUpdate(state.AuthInfo)
				if err != nil {
					return fmt.Errorf("expanding `authentication`: %+v", err)
				}

				linkerProps.AuthInfo = authInfo
			}

			if d.HasChange("scope") {
				linkerProps.Scope = pointer.To(state.Scope)
			}

			if d.HasChange("configuration") {
				linkerProps.ConfigurationInfo = helpers.ExpandConfigurationInfo(state.ConfigurationInfo)
			}

			if d.HasChange("public_network_solution") {
				linkerProps.PublicNetworkSolution = helpers.ExpandPublicNetworkSolution(state.PublicNetworkSolution)
			}

			props := servicelinker.LinkerResource{
				Properties: linkerProps,
			}

			if err := client.LinkerCreateOrUpdateThenPoll(ctx, *id, props); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}
