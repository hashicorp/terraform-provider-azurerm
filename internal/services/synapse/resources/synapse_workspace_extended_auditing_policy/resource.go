// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package synapse_workspace_extended_auditing_policy

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/synapse/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Synapse Workspace Extended Auditing Policy.",
		Create:      resourceSynapseWorkspaceExtendedAuditingPolicyCreateUpdate,
		Read:        resourceSynapseWorkspaceExtendedAuditingPolicyRead,
		Update:      resourceSynapseWorkspaceExtendedAuditingPolicyCreateUpdate,
		Delete:      resourceSynapseWorkspaceExtendedAuditingPolicyDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.WorkspaceExtendedAuditingPolicyID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(synapseWorkspaceExtendedAuditingPolicySchema),
	}
}
