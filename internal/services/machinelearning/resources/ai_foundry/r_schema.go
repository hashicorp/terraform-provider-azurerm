// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ai_foundry

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/applicationinsights/2020-02-02/componentsapis"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01/registries"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.WorkspaceName,
		},

		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"key_vault_id": {
			Description:  "The Key Vault ID that should be used by this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateKeyVaultID,
		},

		"storage_account_id": {
			Description:  "The Storage Account ID that should be used by this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityRequired(),

		"high_business_impact_enabled": {
			Description: "Whether High Business Impact (HBI) should be enabled. Enabling this setting will reduce diagnostic data collected by the service.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			// NOTE: O+C creating a hub that has encryption enabled will set this property to true
			Computed: true,
			ForceNew: true,
		},

		"encryption": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key_vault_id": commonschema.ResourceIDReferenceRequired(&commonids.KeyVaultId{}, "Key Vault"),
					"key_id": {
						Description:  "The Key Vault URI to access the encryption key.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersioned, keyvault.NestedItemTypeKey),
					},
					"user_assigned_identity_id": {
						Description:  "The User Assigned Identity ID that has access to the encryption key.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: commonids.ValidateUserAssignedIdentityID,
						// Can be removed when https://github.com/Azure/azure-rest-api-specs/issues/30625 has been fixed
						DiffSuppressFunc: suppress.CaseDifference,
					},
				},
			},
		},

		"application_insights_id": {
			Description:  "The Application Insights ID that should be used by this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: componentsapis.ValidateComponentID,
		},

		"container_registry_id": {
			Description:  "The Container Registry ID that should be used by this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: registries.ValidateRegistryID,
		},

		"managed_network": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"isolation_mode": {
						Description:  "The isolation mode of the AI Foundry Hub.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice(workspaces.PossibleValuesForIsolationMode(), false),
					},
				},
			},
		},

		"primary_user_assigned_identity": {
			Description:  "The User Assigned Identity ID that represents the AI Foundry Hub identity. This must be set when enabling encryption with a User Assigned Identity.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: commonids.ValidateUserAssignedIdentityID,
		},

		"public_network_access": {
			Description:  "Whether public network access for this AI Service Hub should be enabled.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      workspaces.PublicNetworkAccessEnabled,
			ValidateFunc: validation.StringInSlice(workspaces.PossibleValuesForPublicNetworkAccess(), false),
		},

		"description": {
			Description:  "The description of this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"friendly_name": {
			Description:  "The display name of this AI Foundry Hub.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"discovery_url": {
			Description: "The URL for the discovery service to identify regional endpoints for AI Foundry Hub services.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"workspace_id": {
			Description: "The immutable ID associated with this AI Foundry Hub.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
