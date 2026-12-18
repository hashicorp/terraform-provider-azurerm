// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2025-03-01/autoupgradeprofiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient

			id, err := autoupgradeprofiles.ParseAutoUpgradeProfileID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config KubernetesFleetAutoUpgradeProfileResourceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}
			payload := *existing.Model

			if payload.Properties == nil {
				return fmt.Errorf("retrieving %s: properties were nil", id)
			}

			if metadata.ResourceData.HasChange("channel") {
				payload.Properties.Channel = autoupgradeprofiles.UpgradeChannel(config.Channel)
			}

			if metadata.ResourceData.HasChange("node_image_selection_type") {
				if config.NodeImageSelectionType != "" {
					payload.Properties.NodeImageSelection = &autoupgradeprofiles.AutoUpgradeNodeImageSelection{
						Type: autoupgradeprofiles.AutoUpgradeNodeImageSelectionType(config.NodeImageSelectionType),
					}
				} else {
					payload.Properties.NodeImageSelection = nil
				}
			}

			if metadata.ResourceData.HasChange("enabled") {
				payload.Properties.Disabled = pointer.To(!config.Enabled)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, payload, autoupgradeprofiles.DefaultCreateOrUpdateOperationOptions()); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}
