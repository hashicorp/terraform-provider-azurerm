// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id managednamespaces.ManagedNamespaceId, model *managednamespaces.ManagedNamespace, config KubernetesManagedNamespaceResourceModel) error {
	state := KubernetesManagedNamespaceResourceModel{
		Name:                id.ManagedNamespaceName,
		KubernetesClusterID: commonids.NewKubernetesClusterID(id.SubscriptionId, id.ResourceGroupName, id.ManagedClusterName).ID(),
	}

	if model != nil {
		state.Location = location.Normalize(model.Location)
		state.Tags = pointer.From(model.Tags)

		if props := model.Properties; props != nil {
			state.ResourceQuota = flattenDefaultResourceQuota(props.DefaultResourceQuota)
			state.Annotations = pointer.From(props.Annotations)
			state.NetworkPolicy = flattenNetworkPolicy(props.DefaultNetworkPolicy)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenDefaultResourceQuota(input *managednamespaces.ResourceQuota) []ResourceQuota {
	if input == nil {
		return []ResourceQuota{}
	}
	return []ResourceQuota{{
		CPURequest:    pointer.From(input.CpuRequest),
		CPULimit:      pointer.From(input.CpuLimit),
		MemoryRequest: pointer.From(input.MemoryRequest),
		MemoryLimit:   pointer.From(input.MemoryLimit),
	}}
}

func flattenNetworkPolicy(input *managednamespaces.NetworkPolicies) []NetworkPolicy {
	if input == nil {
		return []NetworkPolicy{}
	}
	return []NetworkPolicy{{
		Egress:  pointer.FromEnum(input.Egress),
		Ingress: pointer.FromEnum(input.Ingress),
	}}
}
