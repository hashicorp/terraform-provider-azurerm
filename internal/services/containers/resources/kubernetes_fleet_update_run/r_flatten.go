// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_update_run

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/updateruns"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/kubernetesfleet"
)

func flattenKubernetesFleetUpdateRunManagedClusterUpdate(input updateruns.ManagedClusterUpdate) []KubernetesFleetUpdateRunResourceManagedClusterUpdateSchema {
	return []KubernetesFleetUpdateRunResourceManagedClusterUpdateSchema{
		{
			NodeImageSelection: flattenKubernetesFleetUpdateRunNodeImageSelection(input.NodeImageSelection),
			Upgrade:            flattenKubernetesFleetUpdateRunUpgrade(input.Upgrade),
		},
	}
}

func flattenKubernetesFleetUpdateRunNodeImageSelection(input *updateruns.NodeImageSelection) []KubernetesFleetUpdateRunResourceManagedClusterUpdateNodeImageSelectionSchema {
	if input == nil {
		return []KubernetesFleetUpdateRunResourceManagedClusterUpdateNodeImageSelectionSchema{}
	}
	return []KubernetesFleetUpdateRunResourceManagedClusterUpdateNodeImageSelectionSchema{
		{
			Type: string(input.Type),
		},
	}
}

func flattenKubernetesFleetUpdateRunUpgrade(input updateruns.ManagedClusterUpgradeSpec) []KubernetesFleetUpdateRunResourceManagedClusterUpdateUpgradeSchema {
	return []KubernetesFleetUpdateRunResourceManagedClusterUpdateUpgradeSchema{
		{
			Type:              string(input.Type),
			KubernetesVersion: pointer.From(input.KubernetesVersion),
		},
	}
}

func flattenKubernetesFleetUpdateRunStage(input []updateruns.UpdateStage) []KubernetesFleetUpdateRunResourceUpdateStageSchema {
	output := make([]KubernetesFleetUpdateRunResourceUpdateStageSchema, 0)
	for _, stage := range input {
		output = append(output, KubernetesFleetUpdateRunResourceUpdateStageSchema{
			Name:                    stage.Name,
			AfterStageWaitInSeconds: pointer.From(stage.AfterStageWaitInSeconds),
			Group:                   flattenKubernetesFleetUpdateRunGroup(stage.Groups),
			BeforeGate:              flattenGates(stage.BeforeGates),
			AfterGate:               flattenGates(stage.AfterGates),
			MaxConcurrency:          kubernetesfleet.Concurrency(stage.MaxConcurrency, "50"),
		})
	}
	return output
}

func flattenKubernetesFleetUpdateRunGroup(input *[]updateruns.UpdateGroup) []KubernetesFleetUpdateRunResourceUpdateGroupSchema {
	output := make([]KubernetesFleetUpdateRunResourceUpdateGroupSchema, 0)
	if input == nil {
		return output
	}

	for _, group := range *input {
		output = append(output, KubernetesFleetUpdateRunResourceUpdateGroupSchema{
			Name:           group.Name,
			BeforeGate:     flattenGates(group.BeforeGates),
			AfterGate:      flattenGates(group.AfterGates),
			MaxConcurrency: kubernetesfleet.Concurrency(group.MaxConcurrency, "1"),
		})
	}

	return output
}

func flattenGates(input *[]updateruns.GateConfiguration) []kubernetesfleet.Gate {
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
