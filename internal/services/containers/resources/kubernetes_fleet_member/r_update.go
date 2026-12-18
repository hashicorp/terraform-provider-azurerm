// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_member

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmembers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.From(metadata.Client).FleetMembersClient

			id, err := fleetmembers.ParseMemberID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config KubernetesFleetMemberResourceSchema
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if existing.Model == nil || existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: model or properties was nil", *id)
			}

			payload := fleetmembers.FleetMember{
				Properties: existing.Model.Properties,
			}
			payload.Properties.ProvisioningState = nil
			payload.Properties.Status = nil

			if metadata.ResourceData.HasChange("group") {
				payload.Properties.Group = &config.Group
			}
			if metadata.ResourceData.HasChange("labels") {
				labels := config.Labels
				if labels == nil {
					labels = map[string]string{}
				}
				payload.Properties.Labels = &labels
			}

			if err := client.CreateThenPoll(ctx, *id, payload, fleetmembers.DefaultCreateOperationOptions()); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}
