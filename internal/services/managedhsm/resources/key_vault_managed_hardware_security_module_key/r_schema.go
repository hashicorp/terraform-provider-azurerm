// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module_key

import (
	"context"
	"math"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Key Vault Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"managed_hsm_id": {
			Description:  "The ID of the Key Vault Managed Hardware Security Module that the key will be owned by.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: managedhsms.ValidateManagedHSMID,
		},

		"key_type": {
			Description: "The Key Type to use for this Key Vault Managed Hardware Security Module Key. More details see [HSM-protected keys](https://learn.microsoft.com/azure/key-vault/keys/about-keys#hsm-protected-keys).",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			// turns out Azure's *really* sensitive about the casing of these
			// issue: https://github.com/Azure/azure-rest-api-specs/issues/1739
			ValidateFunc: validation.StringInSlice([]string{
				string(keyvault.JSONWebKeyTypeECHSM),
				string(keyvault.JSONWebKeyTypeOctHSM),
				string(keyvault.JSONWebKeyTypeRSAHSM),
			}, false),
		},

		"key_size": {
			Description:  "The Size of the RSA key to create in bytes. For example, 1024 or 2048. *Note*: This field is required if `key_type` is `RSA-HSM` or `oct-HSM`.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntBetween(math.MinInt32, math.MaxInt32),
			ExactlyOneOf: []string{"curve"},
		},

		"curve": {
			Description: "The curve to use when creating an `EC-HSM` key. This field is required if `key_type` is `EC-HSM`.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			ValidateFunc: func() pluginsdk.SchemaValidateFunc {
				out := []string{
					string(keyvault.JSONWebKeyCurveNameP256),
					string(keyvault.JSONWebKeyCurveNameP256K),
					string(keyvault.JSONWebKeyCurveNameP384),
					string(keyvault.JSONWebKeyCurveNameP521),
				}
				return validation.StringInSlice(out, false)
			}(),
			DiffSuppressFunc: func(k, old, new string, d *pluginsdk.ResourceData) bool {
				return old == "SECP256K1" && new == string(keyvault.JSONWebKeyCurveNameP256K)
			},
			ExactlyOneOf: []string{"key_size"},
		},

		"key_opts": {
			Description: "A list of JSON web key operations. These values are case-sensitive.",
			Type:        pluginsdk.TypeSet,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
				// turns out Azure's *really* sensitive about the casing of these
				// issue: https://github.com/Azure/azure-rest-api-specs/issues/1739
				ValidateFunc: validation.StringInSlice([]string{
					string(keyvault.JSONWebKeyOperationDecrypt),
					string(keyvault.JSONWebKeyOperationEncrypt),
					string(keyvault.JSONWebKeyOperationSign),
					string(keyvault.JSONWebKeyOperationUnwrapKey),
					string(keyvault.JSONWebKeyOperationVerify),
					string(keyvault.JSONWebKeyOperationWrapKey),
					string(keyvault.JSONWebKeyOperationImport),
				}, false),
			},
		},

		"not_before_date": {
			Description:  "Key not usable before the provided UTC datetime (Y-m-d'T'H:M:S'Z').",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsRFC3339Time,
		},

		"expiration_date": {
			Description:  "Expiration UTC datetime (Y-m-d'T'H:M:S'Z'). When this parameter gets changed on reruns, if newer date is ahead of current date, an update is performed. If the newer date is before the current date, resource will be force created.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsRFC3339Time,
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"versioned_id": {
			Description: "The versioned Key Vault Managed Hardware Security Module Key ID.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff

			// There isn't a way to remove these dates from a key so we'll recreate the resource when they are removed from config
			for _, field := range []string{"not_before_date", "expiration_date"} {
				oldValue, newValue := diff.GetChange(field)
				if oldValue.(string) != "" && newValue.(string) == "" {
					if err := diff.ForceNew(field); err != nil {
						return err
					}
				}
			}

			// if any value has changed, we need to SetNewComputed on versioned_id as any change to the key is a new version
			if diff.HasChanges("key_opts", "not_before_date", "tags", "expiration_date") {
				return diff.SetNewComputed("versioned_id")
			}

			return nil
		},
		Timeout: 5 * time.Minute,
	}
}
