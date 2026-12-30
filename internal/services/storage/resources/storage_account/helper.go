// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account

import (
	"sort"

	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/storageaccounts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SchemaStorageAccountCorsRule(patchEnabled bool) *pluginsdk.Schema {
	// CorsRule "PATCH" method is only supported by blob
	allowedMethods := []string{
		"DELETE",
		"GET",
		"HEAD",
		"MERGE",
		"POST",
		"OPTIONS",
		"PUT",
	}

	if patchEnabled {
		allowedMethods = append(allowedMethods, "PATCH")
	}

	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 5,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"allowed_origins": {
					Description: "A list of origin domains that will be allowed by CORS.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MaxItems:    64,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
				"exposed_headers": {
					Description: "A list of response headers that are exposed to CORS clients.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MinItems:    1,
					MaxItems:    64,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
				"allowed_headers": {
					Description: "A list of headers that are allowed to be a part of the cross-origin request.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MinItems:    1,
					MaxItems:    64,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
				"allowed_methods": {
					Description: "A list of HTTP methods that are allowed to be executed by the origin.",
					Type:        pluginsdk.TypeList,
					Required:    true,
					MaxItems:    64,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringInSlice(allowedMethods, false),
					},
				},
				"max_age_in_seconds": {
					Description:  "The number of seconds the client should cache a preflight response.",
					Type:         pluginsdk.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntBetween(0, 2000000000),
				},
			},
		},
	}
}

func sortedKeysFromSlice(input map[storageaccounts.Kind]struct{}) []string {
	keys := make([]string, 0)
	for key := range input {
		keys = append(keys, string(key))
	}
	sort.Strings(keys)
	return keys
}
