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
