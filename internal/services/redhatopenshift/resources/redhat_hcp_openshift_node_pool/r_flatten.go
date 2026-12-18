// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id nodepools.NodePoolId, model *nodepools.NodePool) error {
	parent := hcpopenshiftclusters.NewHcpOpenShiftClusterID(id.SubscriptionId, id.ResourceGroupName, id.HcpOpenShiftClusterName)
	state := RedHatHcpOpenShiftNodePoolModel{
		Name:      id.NodePoolName,
		ClusterId: parent.ID(),
		Labels:    make(map[string]string),
	}

	if model != nil {
		state.Tags = pointer.From(model.Tags)

		if props := model.Properties; props != nil {
			platform, err := flattenHcpOpenShiftNodePoolPlatform(props.Platform)
			if err != nil {
				return fmt.Errorf("flattening `platform`: %+v", err)
			}

			state.Platform = platform
			state.AutoRepairEnabled = pointer.From(props.AutoRepair)
			state.Replicas = pointer.From(props.Replicas)
			state.NodeDrainTimeoutInMinutes = pointer.From(props.NodeDrainTimeoutMinutes)
			state.AutoScaling = flattenHcpOpenShiftNodePoolAutoScaling(props.AutoScaling)
			state.Version = flattenHcpOpenShiftNodePoolVersion(props.Version)
			state.Labels = flattenHcpOpenShiftNodePoolLabels(props.Labels)
			state.Taints = flattenHcpOpenShiftNodePoolTaints(props.Taints)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenHcpOpenShiftNodePoolPlatform(input nodepools.NodePoolPlatformProfile) ([]HcpOpenShiftNodePoolPlatform, error) {
	platform := HcpOpenShiftNodePoolPlatform{
		VMSize:                  input.VMSize,
		AvailabilityZone:        pointer.From(input.AvailabilityZone),
		EncryptionAtHostEnabled: pointer.From(input.EnableEncryptionAtHost),
	}

	if subnet := pointer.From(input.SubnetId); subnet != "" {
		parsed, err := commonids.ParseSubnetIDInsensitively(subnet)
		if err != nil {
			return nil, err
		}
		platform.SubnetId = parsed.ID()
	}

	if disk := input.OsDisk; disk != nil {
		diskEncryptionSetId := pointer.From(disk.EncryptionSetId)
		if diskEncryptionSetId != "" {
			parsed, err := commonids.ParseDiskEncryptionSetIDInsensitively(diskEncryptionSetId)
			if err != nil {
				return nil, err
			}
			diskEncryptionSetId = parsed.ID()
		}
		platform.OsDisk = []HcpOpenShiftNodePoolOsDisk{
			{
				SizeInGb:               pointer.From(disk.SizeGiB),
				DiskStorageAccountType: pointer.FromEnum(disk.DiskStorageAccountType),
				DiskType:               pointer.FromEnum(disk.DiskType),
				DiskEncryptionSetId:    diskEncryptionSetId,
			},
		}
	}

	return []HcpOpenShiftNodePoolPlatform{platform}, nil
}

func flattenHcpOpenShiftNodePoolAutoScaling(input *nodepools.NodePoolAutoScaling) []HcpOpenShiftNodePoolAutoscaling {
	if input == nil {
		return nil
	}

	return []HcpOpenShiftNodePoolAutoscaling{
		{
			Min: pointer.From(input.Min),
			Max: pointer.From(input.Max),
		},
	}
}

func flattenHcpOpenShiftNodePoolVersion(input *nodepools.NodePoolVersionProfile) []HcpOpenShiftNodePoolVersion {
	if input == nil {
		return nil
	}

	return []HcpOpenShiftNodePoolVersion{
		{
			Id:           input.Id,
			ChannelGroup: pointer.From(input.ChannelGroup),
		},
	}
}

func flattenHcpOpenShiftNodePoolLabels(input *[]nodepools.Label) map[string]string {
	labels := make(map[string]string)
	for _, label := range pointer.From(input) {
		labels[label.Key] = pointer.From(label.Value)
	}

	return labels
}

func flattenHcpOpenShiftNodePoolTaints(input *[]nodepools.Taint) []HcpOpenShiftNodePoolTaint {
	var taints []HcpOpenShiftNodePoolTaint
	for _, taint := range pointer.From(input) {
		taints = append(taints, HcpOpenShiftNodePoolTaint{
			Key:    taint.Key,
			Value:  pointer.From(taint.Value),
			Effect: string(taint.Effect),
		})
	}

	return taints
}
