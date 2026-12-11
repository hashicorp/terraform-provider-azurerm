// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id nodepools.NodePoolId, model nodepools.NodePool) error {
	state, err := flattenHcpOpenShiftNodePool(id, model)
	if err != nil {
		return err
	}
	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}
	return metadata.Encode(state)
}

func flattenHcpOpenShiftNodePool(id nodepools.NodePoolId, input nodepools.NodePool) (*RedHatHcpOpenShiftNodePoolModel, error) {
	parent := hcpopenshiftclusters.NewHcpOpenShiftClusterID(id.SubscriptionId, id.ResourceGroupName, id.HcpOpenShiftClusterName)
	state := &RedHatHcpOpenShiftNodePoolModel{
		Name:      id.NodePoolName,
		ClusterId: parent.ID(),
		Tags:      pointer.From(input.Tags),
		Labels:    make(map[string]string),
	}
	if props := input.Properties; props != nil {
		platform := HcpOpenShiftNodePoolPlatform{
			VMSize:                  props.Platform.VMSize,
			AvailabilityZone:        pointer.From(props.Platform.AvailabilityZone),
			EncryptionAtHostEnabled: pointer.From(props.Platform.EnableEncryptionAtHost),
		}
		state.AutoRepairEnabled = pointer.From(props.AutoRepair)
		state.Replicas = pointer.From(props.Replicas)
		state.NodeDrainTimeoutInMinutes = pointer.From(props.NodeDrainTimeoutMinutes)
		if subnet := pointer.From(props.Platform.SubnetId); subnet != "" {
			parsed, err := commonids.ParseSubnetIDInsensitively(subnet)
			if err != nil {
				return nil, err
			}
			platform.SubnetId = parsed.ID()
		}
		if props.AutoScaling != nil {
			state.AutoScaling = []HcpOpenShiftNodePoolAutoscaling{
				{
					Min: pointer.From(props.AutoScaling.Min),
					Max: pointer.From(props.AutoScaling.Max),
				},
			}
		}
		if props.Version != nil {
			state.Version = []HcpOpenShiftNodePoolVersion{
				{
					Id:           props.Version.Id,
					ChannelGroup: pointer.From(props.Version.ChannelGroup),
				},
			}
		}
		if disk := props.Platform.OsDisk; disk != nil {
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
		state.Platform = []HcpOpenShiftNodePoolPlatform{platform}
		for _, label := range pointer.From(props.Labels) {
			state.Labels[label.Key] = pointer.From(label.Value)
		}
		for _, taint := range pointer.From(props.Taints) {
			state.Taints = append(state.Taints, HcpOpenShiftNodePoolTaint{
				Key:    taint.Key,
				Value:  pointer.From(taint.Value),
				Effect: string(taint.Effect),
			})
		}
	}
	return state, nil
}
