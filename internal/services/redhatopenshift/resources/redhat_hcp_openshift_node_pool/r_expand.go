// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"errors"
	"sort"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
)

func expandHcpOpenShiftNodePool(input RedHatHcpOpenShiftNodePoolModel, parentLocation string) (*nodepools.NodePool, error) {
	if len(input.Platform) != 1 {
		return nil, errors.New("expanding `platform`: exactly one block is required")
	}
	platform := input.Platform[0]
	props := &nodepools.NodePoolProperties{
		AutoRepair:              pointer.To(input.AutoRepairEnabled),
		NodeDrainTimeoutMinutes: pointer.To(input.NodeDrainTimeoutInMinutes),
		Platform: nodepools.NodePoolPlatformProfile{
			VMSize:                 platform.VMSize,
			EnableEncryptionAtHost: pointer.To(platform.EncryptionAtHostEnabled),
		},
	}
	if platform.SubnetId != "" {
		props.Platform.SubnetId = pointer.To(platform.SubnetId)
	}
	if platform.AvailabilityZone != "" {
		props.Platform.AvailabilityZone = pointer.To(platform.AvailabilityZone)
	}
	if len(input.AutoScaling) > 0 {
		props.AutoScaling = &nodepools.NodePoolAutoScaling{
			Min: pointer.To(input.AutoScaling[0].Min),
			Max: pointer.To(input.AutoScaling[0].Max),
		}
	} else {
		props.Replicas = pointer.To(input.Replicas)
	}
	if len(input.Version) > 0 {
		props.Version = &nodepools.NodePoolVersionProfile{
			Id:           input.Version[0].Id,
			ChannelGroup: pointer.To(input.Version[0].ChannelGroup),
		}
	}
	if len(platform.OsDisk) > 0 {
		disk := platform.OsDisk[0]
		props.Platform.OsDisk = &nodepools.OsDiskProfile{}
		if disk.SizeInGb > 0 {
			props.Platform.OsDisk.SizeGiB = pointer.To(disk.SizeInGb)
		}
		if disk.DiskStorageAccountType != "" {
			props.Platform.OsDisk.DiskStorageAccountType = pointer.ToEnum[nodepools.DiskStorageAccountType](disk.DiskStorageAccountType)
		}
		if disk.DiskType != "" {
			props.Platform.OsDisk.DiskType = pointer.ToEnum[nodepools.OsDiskType](disk.DiskType)
		}
		if disk.DiskEncryptionSetId != "" {
			props.Platform.OsDisk.EncryptionSetId = pointer.To(disk.DiskEncryptionSetId)
		}
	}
	labels := make([]nodepools.Label, 0, len(input.Labels))
	keys := make([]string, 0, len(input.Labels))
	for key := range input.Labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		labels = append(labels, nodepools.Label{
			Key:   key,
			Value: pointer.To(input.Labels[key]),
		})
	}
	props.Labels = &labels
	taints := make([]nodepools.Taint, 0, len(input.Taints))
	for _, taint := range input.Taints {
		taints = append(taints, nodepools.Taint{
			Key:    taint.Key,
			Value:  pointer.To(taint.Value),
			Effect: nodepools.Effect(taint.Effect),
		})
	}
	props.Taints = &taints
	return &nodepools.NodePool{
		Location:   location.Normalize(parentLocation),
		Properties: props,
		Tags:       pointer.To(input.Tags),
	}, nil
}
