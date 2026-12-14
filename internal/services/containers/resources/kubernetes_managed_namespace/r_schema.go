// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"location": commonschema.Location(),

		"kubernetes_cluster_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateKubernetesClusterID,
		},

		"resource_quota": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cpu_request": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"cpu_limit": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"memory_request": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"memory_limit": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"adoption_policy": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(managednamespaces.AdoptionPolicyNever),
			ValidateFunc: validation.StringInSlice(managednamespaces.PossibleValuesForAdoptionPolicy(), false),
		},

		"annotations": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"delete_policy": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(managednamespaces.DeletePolicyKeep),
			ValidateFunc: validation.StringInSlice(managednamespaces.PossibleValuesForDeletePolicy(), false),
		},

		"network_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"egress": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(managednamespaces.PolicyRuleAllowAll),
						ValidateFunc: validation.StringInSlice(managednamespaces.PossibleValuesForPolicyRule(), false),
					},
					"ingress": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(managednamespaces.PolicyRuleAllowSameNamespace),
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
