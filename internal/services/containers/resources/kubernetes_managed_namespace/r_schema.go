// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Kubernetes Managed Namespace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.KubernetesManagedNamespaceName,
		},

		"location": commonschema.Location(),

		"kubernetes_cluster_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.KubernetesClusterId{}, "Kubernetes Cluster"),

		"resource_quota": {
			Description: "The default resource quota for the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cpu_request": {
						Description:  "The CPU request for the Managed Namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.KubernetesManagedNamespaceCPUQuantity,
					},
					"cpu_limit": {
						Description:  "The CPU limit for the Managed Namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.KubernetesManagedNamespaceCPUQuantity,
					},
					"memory_request": {
						Description:  "The memory request for the Managed Namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.KubernetesManagedNamespaceMemoryQuantity,
					},
					"memory_limit": {
						Description:  "The memory limit for the Managed Namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.KubernetesManagedNamespaceMemoryQuantity,
					},
				},
			},
		},

		"annotations": {
			Description: "A mapping of annotations assigned to the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeMap,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"network_policy": {
			Description: "The default network policy for the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			// NOTE: O+C Azure sets a default network policy when this block is not specified
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"egress": {
						Description:  "The egress policy for the namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(managednamespaces.PossibleValuesForPolicyRule(), false),
					},
					"ingress": {
						Description:  "The ingress policy for the namespace.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(managednamespaces.PossibleValuesForPolicyRule(), false),
					},
				},
			},
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
