// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package user_assigned_identity

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/managedidentity/2024-11-30/identities"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
		"name": {
			Description: "The name of this User Assigned Identity.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"resource_group_name": commonschema.ResourceGroupName(),

		"isolation_scope": {
			Description: "The isolation scope for the User Assigned Identity.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				// `None` is not exposed
				string(identities.IsolationScopeRegional),
			}, false),
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"client_id": {
			Description: "The ID of the app associated with the Identity.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"principal_id": {
			Description: "The ID of the Service Principal object associated with the created Identity.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"tenant_id": {
			Description: "The ID of the Tenant which the Identity belongs to.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
