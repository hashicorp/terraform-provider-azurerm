// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
)

func flattenLinkedServiceParameters(input *map[string]linkedservices.ParameterSpecification) map[string]any {
	output := make(map[string]any)
	if input == nil {
		return output
	}

	for k, v := range *input {
		// only string parameters are supported at this time
		val, ok := pointer.From(v.DefaultValue).(string)
		if !ok {
			log.Printf("[DEBUG] Skipping parameter `%s` since it's not a string", k)
		}

		output[k] = val
	}

	return output
}

func flattenAzureKeyVaultSecretReference(input *linkedservices.AzureKeyVaultSecretReference) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"linked_service_name": input.Store.ReferenceName,
			"secret_name":         input.SecretName,
		},
	}
}
