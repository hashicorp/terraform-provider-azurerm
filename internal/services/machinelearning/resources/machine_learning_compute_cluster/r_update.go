// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_compute_cluster

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/machinelearningcomputes"
	machinelearningclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceComputeClusterUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := machinelearningclient.From(meta).MachineLearningComputes
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	id, err := machinelearningcomputes.ParseComputeID(d.Id())
	if err != nil {
		return err
	}

	existing, err := client.ComputeGet(ctx, *id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}
	payload := existing.Model
	if payload == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", *id)
	}
	if d.HasChange("identity") {
		identity, err := helpers.ExpandIdentity(d.Get("identity").([]any))
		if err != nil {
			return fmt.Errorf("expanding `identity`: %+v", err)
		}
		payload.Identity = identity
	}

	if d.HasChange("scale_settings") {
		computeClusterProperties, ok := payload.Properties.(machinelearningcomputes.AmlCompute)
		if !ok {
			return fmt.Errorf("retrieving %s: `properties` was not of type AmlCompute", *id)
		}
		computeClusterProperties.Properties.ScaleSettings = expandScaleSettings(d.Get("scale_settings").([]any))
	}

	if d.HasChange("tags") {
		payload.Tags = tags.Expand(d.Get("tags").(map[string]any))
	}

	if err := client.ComputeCreateOrUpdateThenPoll(ctx, *id, *payload); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	return resourceComputeClusterRead(d, meta)
}
