// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
)

func expandDefaultResourceQuota(input []ResourceQuota) *managednamespaces.ResourceQuota {
	if len(input) == 0 {
		return nil
	}
	quota := input[0]
	return &managednamespaces.ResourceQuota{
		CpuRequest:    pointer.To(quota.CPURequest),
		CpuLimit:      pointer.To(quota.CPULimit),
		MemoryRequest: pointer.To(quota.MemoryRequest),
		MemoryLimit:   pointer.To(quota.MemoryLimit),
	}
}

func expandNetworkPolicy(input []NetworkPolicy) *managednamespaces.NetworkPolicies {
	if len(input) == 0 {
		return nil
	}
	policy := input[0]
	result := &managednamespaces.NetworkPolicies{}
	if policy.Egress != "" {
		result.Egress = pointer.ToEnum[managednamespaces.PolicyRule](policy.Egress)
	}
	if policy.Ingress != "" {
		result.Ingress = pointer.ToEnum[managednamespaces.PolicyRule](policy.Ingress)
	}
	return result
}
