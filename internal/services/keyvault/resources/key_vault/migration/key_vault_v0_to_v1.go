// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ pluginsdk.StateUpgrade = KeyVaultV0ToV1{}

type KeyVaultV0ToV1 struct{}

func (KeyVaultV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"location": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"sku": {
			Type:     pluginsdk.TypeList,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"vault_uri": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"tenant_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"access_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			MaxItems: 16,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"tenant_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"object_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"application_id": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
					"certificate_permissions": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"key_permissions": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"secret_permissions": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},

		"enabled_for_deployment": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"enabled_for_disk_encryption": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"enabled_for_template_deployment": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"tags": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}

func (KeyVaultV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		inputAccessPolicies := rawState["access_policy"].([]any)
		if len(inputAccessPolicies) == 0 {
			return rawState, nil
		}

		outputAccessPolicies := make([]any, 0)
		for _, accessPolicy := range inputAccessPolicies {
			policy := accessPolicy.(map[string]any)

			if v, ok := policy["certificate_permissions"]; ok {
				inputCertificatePermissions := v.([]any)
				outputCertificatePermissions := make([]string, 0)
				for _, p := range inputCertificatePermissions {
					permission := p.(string)
					if strings.ToLower(permission) == "all" {
						outputCertificatePermissions = append(outputCertificatePermissions, "create")
						outputCertificatePermissions = append(outputCertificatePermissions, "delete")
						outputCertificatePermissions = append(outputCertificatePermissions, "deleteissuers")
						outputCertificatePermissions = append(outputCertificatePermissions, "get")
						outputCertificatePermissions = append(outputCertificatePermissions, "getissuers")
						outputCertificatePermissions = append(outputCertificatePermissions, "import")
						outputCertificatePermissions = append(outputCertificatePermissions, "list")
						outputCertificatePermissions = append(outputCertificatePermissions, "listissuers")
						outputCertificatePermissions = append(outputCertificatePermissions, "managecontacts")
						outputCertificatePermissions = append(outputCertificatePermissions, "manageissuers")
						outputCertificatePermissions = append(outputCertificatePermissions, "setissuers")
						outputCertificatePermissions = append(outputCertificatePermissions, "update")
						break
					}
				}

				if len(outputCertificatePermissions) > 0 {
					policy["certificate_permissions"] = outputCertificatePermissions
				}
			}

			if v, ok := policy["key_permissions"]; ok {
				inputKeyPermissions := v.([]any)
				outputKeyPermissions := make([]string, 0)
				for _, p := range inputKeyPermissions {
					permission := p.(string)
					if strings.ToLower(permission) == "all" {
						outputKeyPermissions = append(outputKeyPermissions, "backup")
						outputKeyPermissions = append(outputKeyPermissions, "create")
						outputKeyPermissions = append(outputKeyPermissions, "decrypt")
						outputKeyPermissions = append(outputKeyPermissions, "delete")
						outputKeyPermissions = append(outputKeyPermissions, "encrypt")
						outputKeyPermissions = append(outputKeyPermissions, "get")
						outputKeyPermissions = append(outputKeyPermissions, "import")
						outputKeyPermissions = append(outputKeyPermissions, "list")
						outputKeyPermissions = append(outputKeyPermissions, "purge")
						outputKeyPermissions = append(outputKeyPermissions, "recover")
						outputKeyPermissions = append(outputKeyPermissions, "restore")
						outputKeyPermissions = append(outputKeyPermissions, "sign")
						outputKeyPermissions = append(outputKeyPermissions, "unwrapKey")
						outputKeyPermissions = append(outputKeyPermissions, "update")
						outputKeyPermissions = append(outputKeyPermissions, "verify")
						outputKeyPermissions = append(outputKeyPermissions, "wrapKey")
						outputKeyPermissions = append(outputKeyPermissions, "release")
						outputKeyPermissions = append(outputKeyPermissions, "rotate")
						outputKeyPermissions = append(outputKeyPermissions, "getRotationPolicy")
						outputKeyPermissions = append(outputKeyPermissions, "setRotationPolicy")
						break
					}
				}

				if len(outputKeyPermissions) > 0 {
					policy["key_permissions"] = outputKeyPermissions
				}
			}

			if v, ok := policy["secret_permissions"]; ok {
				inputSecretPermissions := v.([]any)
				outputSecretPermissions := make([]string, 0)
				for _, p := range inputSecretPermissions {
					permission := p.(string)
					if strings.ToLower(permission) == "all" {
						outputSecretPermissions = append(outputSecretPermissions, "backup")
						outputSecretPermissions = append(outputSecretPermissions, "delete")
						outputSecretPermissions = append(outputSecretPermissions, "get")
						outputSecretPermissions = append(outputSecretPermissions, "list")
						outputSecretPermissions = append(outputSecretPermissions, "purge")
						outputSecretPermissions = append(outputSecretPermissions, "recover")
						outputSecretPermissions = append(outputSecretPermissions, "restore")
						outputSecretPermissions = append(outputSecretPermissions, "set")
						break
					}
				}

				if len(outputSecretPermissions) > 0 {
					policy["secret_permissions"] = outputSecretPermissions
				}
			}

			outputAccessPolicies = append(outputAccessPolicies, policy)
		}

		rawState["access_policy"] = outputAccessPolicies
		return rawState, nil
	}
}
