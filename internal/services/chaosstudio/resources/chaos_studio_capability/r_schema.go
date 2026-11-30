// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chaos_studio_capability

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"capability_type": {
			Description: "The capability that should be applied to the Chaos Studio Target. For supported values please see this Chaos Studio [Fault Library](https://learn.microsoft.com/azure/chaos-studio/chaos-studio-fault-library).",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"chaos_studio_target_id": {
			Description:  "The Chaos Studio Target that the capability should be applied to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateChaosStudioTargetID,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"urn": {
			Description: "The Unique Resource Name of the Capability.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
