// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_encrypted_value

import (
	"context"
	"crypto/sha1" //nolint:gosec // only shortens the encrypted value into the ID below, not used for security
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	kv "github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type EncryptedValueDataSourceModel struct {
	KeyVaultKeyId         string `tfschema:"key_vault_key_id"`
	Algorithm             string `tfschema:"algorithm"`
	EncryptedData         string `tfschema:"encrypted_data"`
	PlainTextValue        string `tfschema:"plain_text_value"`
	DecodedPlainTextValue string `tfschema:"decoded_plain_text_value"`
}

func (DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"key_vault_key_id": {
			Description:  "The ID of the Key Vault Key which should be used to Decrypt/Encrypt this Value.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersioned, keyvault.NestedItemTypeKey),
		},
		"algorithm": {
			Description: "The Algorithm which should be used to Decrypt/Encrypt this Value.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(kv.JSONWebKeyEncryptionAlgorithmRSA15),
				string(kv.JSONWebKeyEncryptionAlgorithmRSAOAEP),
				string(kv.JSONWebKeyEncryptionAlgorithmRSAOAEP256),
			}, false),
		},
		"encrypted_data": {
			Description: "The Base64 URL Encoded Encrypted Data which should be decrypted into `plain_text_value`.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Sensitive:   true,
		},
		"plain_text_value": {
			Description: "The plain-text value which should be Encrypted into `encrypted_data`.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Sensitive:   true,
		},
	}
}

func (DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"decoded_plain_text_value": {
			Description: "The Base64URL decoded string of `plain_text_value`. Because the API would remove padding characters of `plain_text_value` when encrypting, this attribute is useful to get the original value.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},
	}
}

func (DataSource) ModelObject() any {
	return &EncryptedValueDataSourceModel{}
}

func (e DataSource) ResourceType() string {
	return "azurerm_key_vault_encrypted_value"
}

func (e DataSource) Description() string {
	return "Encrypts or Decrypts a value using a Key Vault Key."
}

func (DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := keyvaultclient.From(metadata.Client).ManagementClient

			var model EncryptedValueDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			if model.EncryptedData == "" && model.PlainTextValue == "" {
				return errors.New("one of `encrypted_data` or `plain_text_value` must be specified - both were empty")
			}
			if model.EncryptedData != "" && model.PlainTextValue != "" {
				return errors.New("only one of `encrypted_data` or `plain_text_value` must be specified - both were specified")
			}

			keyVaultKeyId, err := keyvault.ParseNestedItemID(model.KeyVaultKeyId, keyvault.VersionTypeAny, keyvault.NestedItemTypeAny)
			if err != nil {
				return err
			}

			if model.EncryptedData != "" {
				params := kv.KeyOperationsParameters{
					Algorithm: kv.JSONWebKeyEncryptionAlgorithm(model.Algorithm),
					Value:     pointer.To(model.EncryptedData),
				}
				result, err := client.Decrypt(ctx, keyVaultKeyId.KeyVaultBaseURL, keyVaultKeyId.Name, keyVaultKeyId.Version, params)
				if err != nil {
					return fmt.Errorf("decrypting plain-text value using Key Vault Key ID %q: %+v", model.KeyVaultKeyId, err)
				}
				if result.Result == nil {
					return fmt.Errorf("decrypting plain-text value using Key Vault Key ID %q: `result` was nil", model.KeyVaultKeyId)
				}
				model.PlainTextValue = *result.Result
				if decodedResult, err := base64.RawURLEncoding.DecodeString(*result.Result); err == nil {
					model.DecodedPlainTextValue = string(decodedResult)
				} else {
					log.Printf("[WARN] Failed to decode plain-text value: %+v", err)
				}
			} else {
				params := kv.KeyOperationsParameters{
					Algorithm: kv.JSONWebKeyEncryptionAlgorithm(model.Algorithm),
					Value:     pointer.To(model.PlainTextValue),
				}
				result, err := client.Encrypt(ctx, keyVaultKeyId.KeyVaultBaseURL, keyVaultKeyId.Name, keyVaultKeyId.Version, params)
				if err != nil {
					return fmt.Errorf("encrypting plain-text value using Key Vault Key ID %q: %+v", model.KeyVaultKeyId, err)
				}
				if result.Result == nil {
					return fmt.Errorf("encrypting plain-text value using Key Vault Key ID %q: `result` was nil", model.KeyVaultKeyId)
				}
				model.EncryptedData = *result.Result
			}

			metadata.ResourceData.SetId(fmt.Sprintf("%s-%s-%s", model.KeyVaultKeyId, model.Algorithm, sha1.Sum([]byte(model.EncryptedData)))) //nolint:gosec // part of the ID, changing the hash would change the ID
			return metadata.Encode(&model)
		},
		Timeout: 5 * time.Minute,
	}
}
