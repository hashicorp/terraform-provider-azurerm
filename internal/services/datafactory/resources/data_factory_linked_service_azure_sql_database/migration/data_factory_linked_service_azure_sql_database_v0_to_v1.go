// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"log"

	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type V0ToV1 struct{}

var _ pluginsdk.StateUpgrade = V0ToV1{}

func (V0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"data_factory_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"connection_string": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"description": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"key_vault_connection_string": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"linked_service_name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"secret_name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"key_vault_password": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"linked_service_name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"secret_name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"use_managed_identity": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"service_principal_id": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"service_principal_key": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"tenant_id": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"integration_runtime_name": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"parameters": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"annotations": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"additional_properties": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"credential_name": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
	}
}

func (V0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		oldId := rawState["id"].(string)

		id, err := linkedservices.ParseLinkedServiceIDInsensitively(oldId)
		if err != nil {
			return nil, err
		}

		newId := id.ID()
		log.Printf("[DEBUG] Updating ID from %q to %q", oldId, newId)
		rawState["id"] = newId

		return rawState, nil
	}
}
