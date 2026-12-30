// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func MetaDataSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description:  "A mapping of metadata to assign to this resource.",
		Type:         pluginsdk.TypeMap,
		Optional:     true,
		ValidateFunc: validate.MetaDataKeys,
		Elem: &pluginsdk.Schema{
			Type: pluginsdk.TypeString,
		},
	}
}

func MetaDataComputedSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description:  "A mapping of metadata to assign to this resource.",
		Type:         pluginsdk.TypeMap,
		Optional:     true,
		Computed:     true, // azignore:AZS007 - pre-existing violation
		ValidateFunc: validate.MetaDataKeys,
		Elem: &pluginsdk.Schema{
			Type: pluginsdk.TypeString,
		},
	}
}

func ExpandMetaData(input map[string]any) map[string]string {
	output := make(map[string]string)

	for k, v := range input {
		output[k] = v.(string)
	}

	return output
}

func FlattenMetaData(input map[string]string) map[string]any {
	output := make(map[string]any)

	for k, v := range input {
		output[k] = v
	}

	return output
}
