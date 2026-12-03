// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/securitycenter/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/set"
)

type SecurityCenterIotSecuritySolutionV0ToV1 struct{}

func (s SecurityCenterIotSecuritySolutionV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"location": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"display_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"iothub_ids": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Set:      set.HashStringIgnoreCase,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"additional_workspace": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"data_types": {
						Type:     pluginsdk.TypeSet,
						Required: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"workspace_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
				},
			},
		},

		"disabled_data_sources": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"log_analytics_workspace_id": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"log_unmasked_ips_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"events_to_export": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"recommendations_enabled": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"acr_authentication": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"agent_send_unutilized_msg": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"baseline": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"edge_hub_mem_optimize": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"edge_logging_option": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"inconsistent_module_settings": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"install_agent": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"ip_filter_deny_all": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"ip_filter_permissive_rule": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"open_ports": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"permissive_firewall_policy": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"permissive_input_firewall_rules": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"permissive_output_firewall_rules": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"privileged_docker_options": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"shared_credentials": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},

					"vulnerable_tls_cipher_suite": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
					},
				},
			},
		},

		"query_for_resources": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			Computed: true,
		},

		"query_subscription_ids": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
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

func (s SecurityCenterIotSecuritySolutionV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		oldId := rawState["id"].(string)
		newId, err := parse.IotSecuritySolutionIDInsensitively(oldId)
		if err != nil {
			return nil, err
		}

		log.Printf("[DEBUG] Updating ID from %q to %q", oldId, newId)

		rawState["id"] = newId.ID()
		return rawState, nil
	}
}
