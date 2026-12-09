// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module_role_definition

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

// Arguments ...
// skip `assignable_scopes` field support as https://github.com/Azure/azure-rest-api-specs/issues/23045
func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name in UUID notation of this Key Vault Managed Hardware Security Module Role Definition.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsUUID,
		},

		"managed_hsm_id": {
			Description:  "The ID of the Key Vault Managed Hardware Security Module.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: managedhsms.ValidateManagedHSMID,
		},

		"role_name": {
			Description:  "A display name for this Key Vault Managed Hardware Security Module Role Definition.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"permission": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"actions": {
						Description: "One or more Allowed Actions, such as `*`, `Microsoft.Resources/subscriptions/resourceGroups/read`. See ['Azure Resource Manager Resource Provider operations'](https://learn.microsoft.com/azure/role-based-access-control/resource-provider-operations) for details.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"not_actions": {
						Description: "One or more Disallowed Actions, such as `*`, `Microsoft.Resources/subscriptions/resourceGroups/read`. See ['Azure Resource Manager Resource Provider operations'](https://learn.microsoft.com/azure/role-based-access-control/resource-provider-operations) for details.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"data_actions": {
						Description: "A list of data action permission to grant.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice(func() (res []string) {
								for _, v := range keyvault.PossibleDataActionValues() {
									res = append(res, string(v))
								}
								return
							}(), false),
						},
					},

					"not_data_actions": {
						Description: "A list of data action permission not to grant.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice(func() (res []string) {
								for _, v := range keyvault.PossibleDataActionValues() {
									res = append(res, string(v))
								}
								return
							}(), false),
						},
					},
				},
			},
		},

		"description": {
			Description:  "A text description about this Key Vault Managed Hardware Security Module Role Definition.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"role_type": {
			Description: "The type of the Role Definition.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"resource_manager_id": {
			Description: "The ID of the Role Definition resource without Key Vault base URL.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
