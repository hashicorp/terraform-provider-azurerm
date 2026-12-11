// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package federated_identity_credential

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of this Federated Identity Credential.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"user_assigned_identity_id": {
			Description:  "The ID of the User Assigned Identity for this Federated Identity Credential.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateUserAssignedIdentityID,
		},

		"audience": {
			Description: "The audience for this Federated Identity Credential.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"issuer": {
			Description: "The issuer of this Federated Identity Credential.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"subject": {
			Description: "The subject for this Federated Identity Credential.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
