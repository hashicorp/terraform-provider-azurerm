// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := externalauths.ParseExternalAuthID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config RedHatHcpOpenShiftExternalAuthModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			client := redhatopenshiftclient.From(metadata.Client).ExternalAuthsClient
			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}
			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}
			if existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `properties` was nil", id)
			}

			parameters := *existing.Model
			parameters.SystemData = nil
			parameters.Properties.ProvisioningState = nil
			parameters.Properties.Status = nil

			if metadata.ResourceData.HasChange("issuer") {
				parameters.Properties.Issuer = expandHcpOpenShiftExternalAuthIssuer(config.Issuer)
			}
			if metadata.ResourceData.HasChange("claim") {
				parameters.Properties.Claim = expandHcpOpenShiftExternalAuthClaim(config.Claim)
			}
			if metadata.ResourceData.HasChange("client") {
				parameters.Properties.Clients = expandHcpOpenShiftExternalAuthClients(config.Clients)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
