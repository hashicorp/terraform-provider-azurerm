// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"log"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SpringCloudV0ToV1 struct{}

func (s SpringCloudV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"location": {
			Type:     schema.TypeString,
			Required: true,
		},

		"resource_group_name": {
			Type:     schema.TypeString,
			Required: true,
		},

		"sku_name": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"build_agent_pool_size": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"log_stream_public_endpoint_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"network": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"app_subnet_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"service_runtime_subnet_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"cidr_ranges": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"app_network_resource_group": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						Computed: true,
					},

					"read_timeout_seconds": {
						Type:     pluginsdk.TypeInt,
						Optional: true,
					},

					"service_runtime_network_resource_group": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						Computed: true,
					},
				},
			},
		},

		"config_server_git_setting": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"uri": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"label": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"search_paths": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"http_basic_auth": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"username": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"password": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
							},
						},
					},

					"ssh_auth": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"private_key": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"host_key": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},

								"host_key_algorithm": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},

								"strict_host_key_checking_enabled": {
									Type:     pluginsdk.TypeBool,
									Optional: true,
								},
							},
						},
					},

					"repository": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"uri": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"label": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},

								"pattern": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"search_paths": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"http_basic_auth": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"username": {
												Type:     pluginsdk.TypeString,
												Required: true,
											},

											"password": {
												Type:     pluginsdk.TypeString,
												Required: true,
											},
										},
									},
								},

								"ssh_auth": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"private_key": {
												Type:     pluginsdk.TypeString,
												Required: true,
											},

											"host_key": {
												Type:     pluginsdk.TypeString,
												Optional: true,
											},

											"host_key_algorithm": {
												Type:     pluginsdk.TypeString,
												Optional: true,
											},

											"strict_host_key_checking_enabled": {
												Type:     pluginsdk.TypeBool,
												Optional: true,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},

		"trace": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"connection_string": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"sample_rate": {
						Type:     pluginsdk.TypeFloat,
						Optional: true,
					},
				},
			},
		},

		"service_registry_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"outbound_public_ip_addresses": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"required_network_traffic_rules": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"protocol": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"port": {
						Type:     pluginsdk.TypeInt,
						Computed: true,
					},

					"ip_addresses": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"fqdns": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"direction": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"zone_redundant": {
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

		"service_registry_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}

func (s SpringCloudV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		oldId := rawState["id"].(string)
		newId, err := commonids.ParseSpringCloudServiceIDInsensitively(oldId)
		if err != nil {
			return nil, err
		}

		log.Printf("[DEBUG] Updating ID from %q to %q", oldId, newId)

		rawState["id"] = newId.ID()
		return rawState, nil
	}
}
