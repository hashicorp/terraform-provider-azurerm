// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package synapse_workspace_extended_auditing_policy

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/synapse/2021-06-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func synapseWorkspaceExtendedAuditingPolicySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"synapse_workspace_id": {
			Description:  "The ID of the Synapse Workspace to set the extended auditing policy.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(workspaces.ParseWorkspaceIDInsensitively),
		},

		"storage_endpoint": {
			Description:  "The blob storage endpoint (e.g. <https://example.blob.core.windows.net>). This blob storage will hold all extended auditing logs.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsURLWithHTTPS,
		},

		"storage_account_access_key": {
			Description:  "The access key to use for the auditing Storage Account.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"storage_account_access_key_is_secondary": {
			Description: "Whether `storage_account_access_key` is the Storage Account's secondary key.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"retention_in_days": {
			Description:  "The number of days to retain logs for in the Storage Account.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 3285),
		},

		"log_monitoring_enabled": {
			Description: "Whether to enable audit events to Azure Monitor. To enable server audit events to Azure Monitor, enable its master database audit events to Azure Monitor.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},
	}
}
