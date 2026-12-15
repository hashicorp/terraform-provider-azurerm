// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func keyVaultManagedHardwareSecurityModuleSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Key Vault Managed Hardware Security Module.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ManagedHardwareSecurityModuleName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"sku_name": {
			Description: "The name of the SKU used for this Key Vault Managed Hardware Security Module.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(managedhsms.ManagedHsmSkuNameStandardBOne),
			}, false),
		},

		"admin_object_ids": {
			Description: "A list of administrators object IDs for the Key Vault Managed Hardware Security Module.",
			Type:        pluginsdk.TypeSet,
			Required:    true,
			ForceNew:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.IsUUID,
			},
		},

		"tenant_id": {
			Description:  "The Azure Active Directory Tenant ID that should be used for authenticating requests to the Key Vault Managed Hardware Security Module.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsUUID,
		},

		"purge_protection_enabled": {
			Description: "Whether purge protection is enabled for this Key Vault Managed Hardware Security Module.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
		},

		"soft_delete_retention_days": {
			Description:  "The number of days that items should be retained for once soft-deleted.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ForceNew:     true,
			Default:      90,
			ValidateFunc: validation.IntBetween(7, 90),
		},

		"hsm_uri": {
			Description: "The URI of the Key Vault Managed Hardware Security Module, used for performing operations on keys.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"public_network_access_enabled": {
			Description: "Whether traffic from public networks is permitted.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"network_acls": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"default_action": {
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(managedhsms.PossibleValuesForNetworkRuleAction(), false),
					},
					"bypass": {
						Description:  "Which traffic can bypass the network rules.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(managedhsms.PossibleValuesForNetworkRuleBypassOptions(), false),
					},
				},
			},
		},

		"security_domain_key_vault_certificate_ids": {
			Description:  "A list of Key Vault Certificates resource IDs (minimum of three and up to a maximum of 10) to activate this Managed HSM. For more information, see [activate-your-managed-hsm](https://learn.microsoft.com/azure/key-vault/managed-hsm/quick-create-cli#activate-your-managed-hsm).",
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MinItems:     3,
			MaxItems:     10,
			RequiredWith: []string{"security_domain_quorum"},
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersioned, keyvault.NestedItemTypeCertificate),
			},
		},

		"security_domain_quorum": {
			Description:  "The minimum number of shares required to decrypt the security domain for recovery.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(2, 10),
			RequiredWith: []string{"security_domain_key_vault_certificate_ids"},
		},

		"security_domain_encrypted_data": {
			Description: "This attribute can be used for disaster recovery or when creating another Managed HSM that shares the same security domain.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		// https://github.com/Azure/azure-rest-api-specs/issues/13365
		"tags": commonschema.Tags(),
	}
}
