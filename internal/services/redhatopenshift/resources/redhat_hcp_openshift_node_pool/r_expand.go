// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"sort"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
)

func expandHcpOpenShiftNodePoolPlatform(input []HcpOpenShiftNodePoolPlatform) nodepools.NodePoolPlatformProfile {
	if len(input) == 0 {
		return nodepools.NodePoolPlatformProfile{}
	}

	platform := input[0]
	result := nodepools.NodePoolPlatformProfile{
		VMSize:                 platform.VMSize,
		EnableEncryptionAtHost: pointer.To(platform.EncryptionAtHostEnabled),
	}

	if platform.SubnetId != "" {
		result.SubnetId = pointer.To(platform.SubnetId)
	}

	if platform.AvailabilityZone != "" {
		result.AvailabilityZone = pointer.To(platform.AvailabilityZone)
	}

	if len(platform.OsDisk) > 0 {
		disk := platform.OsDisk[0]
		result.OsDisk = &nodepools.OsDiskProfile{}

		if disk.SizeInGb > 0 {
			result.OsDisk.SizeGiB = pointer.To(disk.SizeInGb)
		}

		if disk.DiskStorageAccountType != "" {
			result.OsDisk.DiskStorageAccountType = pointer.ToEnum[nodepools.DiskStorageAccountType](disk.DiskStorageAccountType)
		}

		if disk.DiskType != "" {
			result.OsDisk.DiskType = pointer.ToEnum[nodepools.OsDiskType](disk.DiskType)
		}

		if disk.DiskEncryptionSetId != "" {
			result.OsDisk.EncryptionSetId = pointer.To(disk.DiskEncryptionSetId)
		}
	}

	return result
}

func expandHcpOpenShiftNodePoolAutoScaling(input []HcpOpenShiftNodePoolAutoscaling) *nodepools.NodePoolAutoScaling {
	if len(input) == 0 {
		return nil
	}

	return &nodepools.NodePoolAutoScaling{
		Min: pointer.To(input[0].Min),
		Max: pointer.To(input[0].Max),
	}
}

func expandHcpOpenShiftNodePoolVersion(input []HcpOpenShiftNodePoolVersion) *nodepools.NodePoolVersionProfile {
	if len(input) == 0 {
		return nil
	}

	return &nodepools.NodePoolVersionProfile{
		Id:           input[0].Id,
		ChannelGroup: pointer.To(input[0].ChannelGroup),
	}
}

func expandHcpOpenShiftNodePoolLabels(input map[string]string) *[]nodepools.Label {
	labels := make([]nodepools.Label, 0, len(input))
	keys := make([]string, 0, len(input))
	for key := range input {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	for _, key := range keys {
		labels = append(labels, nodepools.Label{
			Key:   key,
			Value: pointer.To(input[key]),
		})
	}

	return &labels
}

func expandHcpOpenShiftNodePoolTaints(input []HcpOpenShiftNodePoolTaint) *[]nodepools.Taint {
	taints := make([]nodepools.Taint, 0, len(input))
	for _, taint := range input {
		taints = append(taints, nodepools.Taint{
			Key:    taint.Key,
			Value:  pointer.To(taint.Value),
			Effect: nodepools.Effect(taint.Effect),
		})
	}

	return &taints
}
