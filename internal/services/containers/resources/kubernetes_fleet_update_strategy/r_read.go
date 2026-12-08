// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_update_strategy

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetupdatestrategies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/kubernetesfleet"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.From(metadata.Client).FleetUpdateStrategiesClient
			schema := KubernetesFleetUpdateStrategyResourceSchema{}

			id, err := fleetupdatestrategies.ParseUpdateStrategyID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(*id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			if model := resp.Model; model != nil {
				schema.Name = id.UpdateStrategyName
				schema.KubernetesFleetManagerId = fleetupdatestrategies.NewFleetID(id.SubscriptionId, id.ResourceGroupName, id.FleetName).ID()
				if model.Properties != nil {
					schema.Stage = flattenKubernetesFleetUpdateStrategyStage(model.Properties.Strategy.Stages)
				}
			}

			return metadata.Encode(&schema)
		},
	}
}

func flattenKubernetesFleetUpdateStrategyStage(input []fleetupdatestrategies.UpdateStage) []KubernetesFleetUpdateStrategyResourceUpdateStageSchema {
	output := make([]KubernetesFleetUpdateStrategyResourceUpdateStageSchema, 0)
	for _, stage := range input {
		output = append(output, KubernetesFleetUpdateStrategyResourceUpdateStageSchema{
			Name:                    stage.Name,
			AfterStageWaitInSeconds: pointer.From(stage.AfterStageWaitInSeconds),
			Group:                   flattenKubernetesFleetUpdateStrategyGroup(stage.Groups),
			BeforeGate:              flattenGates(stage.BeforeGates),
			AfterGate:               flattenGates(stage.AfterGates),
			MaxConcurrency:          kubernetesfleet.Concurrency(stage.MaxConcurrency, "50"),
		})
	}
	return output
}

func flattenKubernetesFleetUpdateStrategyGroup(input *[]fleetupdatestrategies.UpdateGroup) []KubernetesFleetUpdateStrategyResourceUpdateGroupSchema {
	output := make([]KubernetesFleetUpdateStrategyResourceUpdateGroupSchema, 0)
	if input == nil {
		return output
	}
	for _, group := range *input {
		output = append(output, KubernetesFleetUpdateStrategyResourceUpdateGroupSchema{
			Name:           group.Name,
			BeforeGate:     flattenGates(group.BeforeGates),
			AfterGate:      flattenGates(group.AfterGates),
			MaxConcurrency: kubernetesfleet.Concurrency(group.MaxConcurrency, "1"),
		})
	}
	return output
}

func flattenGates(input *[]fleetupdatestrategies.GateConfiguration) []kubernetesfleet.Gate {
	out := make([]kubernetesfleet.Gate, 0)
	if input != nil {
		for _, gate := range *input {
			out = append(out, kubernetesfleet.Gate{
				Type:        string(gate.Type),
				DisplayName: pointer.From(gate.DisplayName),
			})
		}
	}
	return out
}

type KubernetesFleetUpdateStrategyResourceSchema struct {
	KubernetesFleetManagerId string                                                   `tfschema:"kubernetes_fleet_manager_id"`
	Name                     string                                                   `tfschema:"name"`
	Stage                    []KubernetesFleetUpdateStrategyResourceUpdateStageSchema `tfschema:"stage"`
}

type KubernetesFleetUpdateStrategyResourceUpdateGroupSchema struct {
	Name           string                 `tfschema:"name"`
	BeforeGate     []kubernetesfleet.Gate `tfschema:"before_gate"`
	AfterGate      []kubernetesfleet.Gate `tfschema:"after_gate"`
	MaxConcurrency string                 `tfschema:"max_concurrency"`
}

type KubernetesFleetUpdateStrategyResourceUpdateStageSchema struct {
	AfterStageWaitInSeconds int64                                                    `tfschema:"after_stage_wait_in_seconds"`
	Group                   []KubernetesFleetUpdateStrategyResourceUpdateGroupSchema `tfschema:"group"`
	Name                    string                                                   `tfschema:"name"`
	BeforeGate              []kubernetesfleet.Gate                                   `tfschema:"before_gate"`
	AfterGate               []kubernetesfleet.Gate                                   `tfschema:"after_gate"`
	MaxConcurrency          string                                                   `tfschema:"max_concurrency"`
}
