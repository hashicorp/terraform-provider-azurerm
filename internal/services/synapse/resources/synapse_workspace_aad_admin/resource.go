// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package synapse_workspace_aad_admin

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/synapse/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an Azure Active Directory Administrator setting for a Synapse Workspace.",
		Create:      resourceSynapseWorkspaceAADAdminCreateUpdate,
		Read:        resourceSynapseWorkspaceAADAdminRead,
		Update:      resourceSynapseWorkspaceAADAdminCreateUpdate,
		Delete:      resourceSynapseWorkspaceAADAdminDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.WorkspaceAADAdminID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(synapseWorkspaceAadAdminSchema),
	}
}
