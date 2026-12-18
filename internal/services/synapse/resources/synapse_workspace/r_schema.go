// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package synapse_workspace

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/purview/2021-07-01/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/synapse/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func synapseWorkspaceSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Synapse Workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.WorkspaceName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"storage_data_lake_gen2_filesystem_id": {
			Description:  "The ID of storage Data Lake gen2 filesystem resource.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsURLWithPath,
		},

		"sql_administrator_login": {
			Description:  "The login name of the SQL administrator. If this is not provided `customer_managed_key` must be provided.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validate.SqlAdministratorLoginName,
		},

		"sql_administrator_login_password": {
			Description: "The Password associated with the `sql_administrator_login` for the SQL administrator. If this is not provided `customer_managed_key` must be provided.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Sensitive:   true,
		},

		"linking_allowed_for_aad_tenant_ids": {
			Description: "Allowed AAD Tenant IDs For Linking.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"compute_subnet_id": {
			Description:  "Subnet ID used for computes in workspace.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateSubnetID,
		},

		"data_exfiltration_protection_enabled": {
			Description: "Whether data exfiltration protection is enabled in this workspace. If set to `true`, `managed_virtual_network_enabled` must also be set to `true`.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
		},

		"managed_virtual_network_enabled": {
			Description: "Whether Virtual Network is enabled for all computes in this workspace.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
		},

		"connectivity_endpoints": {
			Description: "A map of Connectivity endpoints for this Synapse Workspace.",
			Type:        pluginsdk.TypeMap,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"managed_resource_group_name": commonschema.ResourceGroupNameOptionalComputed(),

		"azure_devops_repo": {
			Type:          pluginsdk.TypeList,
			Optional:      true,
			MaxItems:      1,
			ConflictsWith: []string{"github_repo"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"account_name": {
						Description:  "The Azure DevOps account name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"branch_name": {
						Description:  "The collaboration branch of the repository to get code from.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"last_commit_id": {
						Description:  "The last commit ID.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"project_name": {
						Description:  "The name of the Azure DevOps project.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"repository_name": {
						Description:  "The name of the git repository.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"root_folder": {
						Description:  "The root folder within the repository. Set to `/` for the top level.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.RepoRootFolder(),
					},
					"tenant_id": {
						Description:  "The ID of the tenant for the Azure DevOps account.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.IsUUID,
					},
				},
			},
		},

		"github_repo": {
			Type:          pluginsdk.TypeList,
			Optional:      true,
			MaxItems:      1,
			ConflictsWith: []string{"azure_devops_repo"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"account_name": {
						Description:  "The GitHub account name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"branch_name": {
						Description:  "The collaboration branch of the repository to get code from.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"git_url": {
						Description:  "The GitHub Enterprise host name. For example: `https://github.<mydomain>.com`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.IsURLWithHTTPS,
					},
					"last_commit_id": {
						Description:  "The last commit ID.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"repository_name": {
						Description:  "The name of the git repository.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"root_folder": {
						Description:  "The root folder within the repository. Set to `/` for the top level.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.RepoRootFolder(),
					},
				},
			},
		},

		"public_network_access_enabled": {
			Description: "Whether public network access is allowed for the Cognitive Account.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"purview_id": {
			Description:  "The ID of Purview Account.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: account.ValidateAccountID,
		},

		"sql_identity_control_enabled": {
			Description: "Whether pipelines (running as workspace's System Assigned Identity) are allowed to access SQL pools.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"customer_managed_key": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			ConflictsWith: func() []string {
				return []string{}
			}(),
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key_versionless_id": {
						Description:  "The Azure Key Vault Key Versionless ID to be used as the Customer Managed Key (CMK) for double encryption (e.g. `https://example-keyvault.vault.azure.net/type/cmk/`).",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersionless, keyvault.NestedItemTypeKey),
					},

					// Default to cmk to ensure backwards compatibility with previous version that hardcoded the key name to cmk
					"key_name": {
						Description: "An identifier for the key. Name needs to match the name of the key used with the `azurerm_synapse_workspace_key` resource.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Default:     "cmk",
					},

					"user_assigned_identity_id": {
						Description: "The User Assigned Identity ID to be used for accessing the Customer Managed Key for encryption.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},
				},
			},
		},

		"azuread_authentication_only": {
			Description: "Whether to allow only Entra ID authentication to resources within this Synapse Workspace.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"tags": commonschema.Tags(),
	}
}
