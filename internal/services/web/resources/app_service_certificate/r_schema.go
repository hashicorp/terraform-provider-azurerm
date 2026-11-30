// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_certificate

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func appServiceCertificateSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "Specifies the name of the certificate.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"pfx_blob": {
			Description:  "The base64-encoded contents of the certificate.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsBase64,
		},

		"password": {
			Description:  "The password to access the certificate's private key.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validation.NoZeroValues,
		},

		"key_vault_id": {
			Description:  "The ID of the Key Vault.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateKeyVaultID,
			RequiredWith: []string{"key_vault_secret_id"},
		},

		"key_vault_secret_id": {
			Description:      "The ID of the Key Vault secret.",
			Type:             pluginsdk.TypeString,
			Optional:         true,
			ForceNew:         true,
			ValidateFunc:     keyvault.ValidateNestedItemID(keyvault.VersionTypeAny, keyvault.NestedItemTypeAny),
			DiffSuppressFunc: suppress.DiffSuppressIgnoreKeyVaultKeyVersion,
			ConflictsWith:    []string{"pfx_blob", "password"},
			ExactlyOneOf:     []string{"key_vault_secret_id", "pfx_blob"},
		},

		"app_service_plan_id": {
			Description: "The ID of the associated App Service plan.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
		},

		"friendly_name": {
			Description: "The friendly name of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"subject_name": {
			Description: "The subject name of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"host_names": {
			Description: "List of host names the certificate applies to.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"issuer": {
			Description: "The name of the certificate issuer.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"issue_date": {
			Description: "The issue date for the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"expiration_date": {
			Description: "The expiration date for the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"thumbprint": {
			Description: "The thumbprint for the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"hosting_environment_profile_id": {
			Description: "The ID of the App Service Environment where the certificate is in use.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.Tags(),
	}
}
