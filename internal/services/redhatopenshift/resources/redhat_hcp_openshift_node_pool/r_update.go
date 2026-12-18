// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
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

			parameters := *existing.Model
			parameters.SystemData = nil
			parameters.Properties.ProvisioningState = nil
			parameters.Properties.Status = nil

			if metadata.ResourceData.HasChanges("auto_scaling", "replicas") {
				parameters.Properties.AutoScaling = expandHcpOpenShiftNodePoolAutoScaling(config.AutoScaling)
				parameters.Properties.Replicas = nil
				if len(config.AutoScaling) == 0 {
					parameters.Properties.Replicas = pointer.To(config.Replicas)
				}
			}
			if metadata.ResourceData.HasChange("labels") {
				parameters.Properties.Labels = expandHcpOpenShiftNodePoolLabels(config.Labels)
			}
			if metadata.ResourceData.HasChange("node_drain_timeout_in_minutes") {
				parameters.Properties.NodeDrainTimeoutMinutes = pointer.To(config.NodeDrainTimeoutInMinutes)
			}
			if metadata.ResourceData.HasChange("taint") {
				parameters.Properties.Taints = expandHcpOpenShiftNodePoolTaints(config.Taints)
			}
			if metadata.ResourceData.HasChange("version") {
				parameters.Properties.Version = expandHcpOpenShiftNodePoolVersion(config.Version)
			}
			if metadata.ResourceData.HasChange("tags") {
				parameters.Tags = pointer.To(config.Tags)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
