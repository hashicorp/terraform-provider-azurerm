package kubernetes_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id managednamespaces.ManagedNamespaceId, model *managednamespaces.ManagedNamespace, config KubernetesManagedNamespaceResourceModel) error {
	kubernetesClusterId := commonids.NewKubernetesClusterID(id.SubscriptionId, id.ResourceGroupName, id.ManagedClusterName)

	state := KubernetesManagedNamespaceResourceModel{
		Name:                id.ManagedNamespaceName,
		KubernetesClusterID: kubernetesClusterId.ID(),
	}

	if model != nil {
		state.Location = location.Normalize(model.Location)
		state.Tags = pointer.From(model.Tags)

		if props := model.Properties; props != nil {
			if quota := props.DefaultResourceQuota; quota != nil {
				state.ResourceQuota = []ResourceQuota{
					{
						CPURequest:    pointer.From(quota.CpuRequest),
						CPULimit:      pointer.From(quota.CpuLimit),
						MemoryRequest: pointer.From(quota.MemoryRequest),
						MemoryLimit:   pointer.From(quota.MemoryLimit),
					},
				}
			}
		}
	}

	return metadata.Encode(&state)
}
