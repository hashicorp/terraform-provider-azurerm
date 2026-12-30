// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_table_entity

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-06-01/tables"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func storageTableEntitySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_table_id": {
			Description:  "The ID of the Storage Table in which this entity will be placed.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: tables.ValidateTableID,
		},

		"partition_key": {
			Description:  "The key for the partition where the entity will be inserted/merged.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"row_key": {
			Description:  "The key for the row where the entity will be inserted/merged.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"entity": {
			Description: "A map of key/value pairs that describe the entity to be inserted/merged in to the Storage Table.",
			Type:        pluginsdk.TypeMap,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}
