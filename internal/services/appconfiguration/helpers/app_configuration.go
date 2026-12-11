// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/Azure/go-autorest/autorest"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appconfiguration/2024-05-01/configurationstores"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appconfiguration/2024-05-01/replicas"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/kermit/sdk/appconfiguration/1.0/appconfiguration"
)

func FlattenAppConfigurationEncryption(input *configurationstores.EncryptionProperties) []any {
	if input == nil || input.KeyVaultProperties == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"identity_client_id":       input.KeyVaultProperties.IdentityClientId,
			"key_vault_key_identifier": input.KeyVaultProperties.KeyIdentifier,
		},
	}
}

func FlattenAppConfigurationReplicas(input []replicas.Replica) ([]any, error) {
	results := make([]any, 0)
	for _, v := range input {
		if v.Properties == nil {
			return results, fmt.Errorf("retrieving Replica %s Properties is nil", *v.Id)
		}

		replicaId, err := replicas.ParseReplicaIDInsensitively(pointer.From(v.Id))
		if err != nil {
			return results, err
		}

		result := map[string]any{
			"name":     pointer.From(v.Name),
			"location": location.Normalize(pointer.From(v.Location)),
			"endpoint": pointer.From(v.Properties.Endpoint),
			"id":       replicaId.ID(),
		}
		results = append(results, result)
	}
	return results, nil
}

func ResourceConfigurationStoreReplicaHash(input any) int {
	var buf bytes.Buffer
	if rawData, ok := input.(map[string]any); ok {
		buf.WriteString(rawData["name"].(string))
		buf.WriteString(location.Normalize(rawData["location"].(string)))
	}
	return pluginsdk.HashString(buf.String())
}

func AppConfigurationGetKeyRefreshFunc(ctx context.Context, client *appconfiguration.BaseClient, key, label string) pluginsdk.StateRefreshFunc {
	return func() (any, string, error) {
		res, err := client.GetKeyValue(ctx, key, label, "", "", "", []appconfiguration.KeyValueFields{})
		if err != nil {
			if v, ok := errors.AsType[autorest.DetailedError](err); ok {
				if response.WasForbidden(v.Response) {
					return "Forbidden", "Forbidden", nil
				}
				if response.WasNotFound(v.Response) {
					return "NotFound", "NotFound", nil
				}
			}
			return res, "Error", nil
		}

		return res, "Exists", nil
	}
}
