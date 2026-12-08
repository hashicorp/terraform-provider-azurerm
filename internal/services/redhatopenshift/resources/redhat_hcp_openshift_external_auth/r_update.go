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

			expanded, err := expandHcpOpenShiftExternalAuth(config)
			if err != nil {
				return err
			}

			parameters := *existing.Model
			parameters.SystemData = nil
			parameters.Properties.ProvisioningState = nil
			parameters.Properties.Status = nil

			if metadata.ResourceData.HasChange("issuer.0.url") {
				parameters.Properties.Issuer.Url = expanded.Properties.Issuer.Url
			}
			if metadata.ResourceData.HasChange("issuer.0.audiences") {
				parameters.Properties.Issuer.Audiences = expanded.Properties.Issuer.Audiences
			}
			if metadata.ResourceData.HasChange("issuer.0.ca") {
				parameters.Properties.Issuer.Ca = expanded.Properties.Issuer.Ca
			}
			if metadata.ResourceData.HasChange("claim.0.mappings.0.username.0.claim") {
				parameters.Properties.Claim.Mappings.Username.Claim = expanded.Properties.Claim.Mappings.Username.Claim
			}
			if metadata.ResourceData.HasChange("claim.0.mappings.0.username.0.prefix") {
				parameters.Properties.Claim.Mappings.Username.Prefix = expanded.Properties.Claim.Mappings.Username.Prefix
			}
			if metadata.ResourceData.HasChange("claim.0.mappings.0.username.0.prefix_policy") {
				parameters.Properties.Claim.Mappings.Username.PrefixPolicy = expanded.Properties.Claim.Mappings.Username.PrefixPolicy
			}
			if metadata.ResourceData.HasChange("claim.0.mappings.0.groups") {
				parameters.Properties.Claim.Mappings.Groups = expanded.Properties.Claim.Mappings.Groups
			}
			if metadata.ResourceData.HasChange("claim.0.validation_rule") {
				parameters.Properties.Claim.ValidationRules = expanded.Properties.Claim.ValidationRules
			}
			if metadata.ResourceData.HasChange("client") {
				parameters.Properties.Clients = expanded.Properties.Clients
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
