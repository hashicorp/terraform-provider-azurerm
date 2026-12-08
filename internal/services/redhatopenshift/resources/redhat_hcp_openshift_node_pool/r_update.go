// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := nodepools.ParseNodePoolID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config RedHatHcpOpenShiftNodePoolModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			client := redhatopenshiftclient.From(metadata.Client).NodePoolsClient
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

			expanded, err := expandHcpOpenShiftNodePool(config, existing.Model.Location)
			if err != nil {
				return err
			}

			parameters := *existing.Model
			parameters.SystemData = nil
			parameters.Properties.ProvisioningState = nil
			parameters.Properties.Status = nil

			if metadata.ResourceData.HasChanges("auto_scaling", "replicas") {
				parameters.Properties.AutoScaling = expanded.Properties.AutoScaling
				parameters.Properties.Replicas = expanded.Properties.Replicas
			}
			if metadata.ResourceData.HasChange("labels") {
				parameters.Properties.Labels = expanded.Properties.Labels
			}
			if metadata.ResourceData.HasChange("node_drain_timeout_in_minutes") {
				parameters.Properties.NodeDrainTimeoutMinutes = expanded.Properties.NodeDrainTimeoutMinutes
			}
			if metadata.ResourceData.HasChange("taints") {
				parameters.Properties.Taints = expanded.Properties.Taints
			}
			if metadata.ResourceData.HasChange("version") {
				parameters.Properties.Version = expanded.Properties.Version
			}
			if metadata.ResourceData.HasChange("tags") {
				parameters.Tags = expanded.Tags
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
