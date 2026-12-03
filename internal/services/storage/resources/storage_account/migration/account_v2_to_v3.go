// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func accountSchemaForV2() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"location": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"account_kind": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"account_tier": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"account_replication_type": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		// Only valid for BlobStorage & StorageV2 accounts, defaults to "Hot" in create function
		"access_tier": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			Computed: true,
		},

		"azure_files_authentication": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"directory_type": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"active_directory": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"storage_sid": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"domain_guid": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"domain_name": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"domain_sid": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"forest_name": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"netbios_domain_name": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
							},
						},
					},
				},
			},
		},

		"custom_domain": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"use_subdomain": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},
				},
			},
		},

		"enable_https_traffic_only": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  true,
		},

		"min_tls_version": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"is_hns_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			ForceNew: true,
			Default:  false,
		},

		"nfsv3_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			ForceNew: true,
			Default:  false,
		},

		"allow_blob_public_access": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  false,
		},

		"shared_access_key_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  true,
		},

		"network_rules": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"bypass": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Computed: true,
						Set:      pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"ip_rules": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Computed: true,
						Set:      pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"virtual_network_subnet_ids": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						Computed: true,
						Set:      pluginsdk.HashString,
						Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
					},

					"default_action": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"private_link_access": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"endpoint_resource_id": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},

								"endpoint_tenant_id": {
									Type:     pluginsdk.TypeString,
									Optional: true,
									Computed: true,
								},
							},
						},
					},
				},
			},
		},

		"identity": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"type": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},
					"principal_id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"tenant_id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"identity_ids": {
						Type:     pluginsdk.TypeSet,
						Optional: true,
						MinItems: 1,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},

		"blob_properties": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cors_rule": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 5,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"allowed_origins": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"exposed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_methods": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"max_age_in_seconds": {
									Type:     pluginsdk.TypeInt,
									Required: true,
								},
							},
						},
					},
					"delete_retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
									Default:  7,
								},
							},
						},
					},

					"versioning_enabled": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},

					"change_feed_enabled": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},

					"default_service_version": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						Computed: true,
					},

					"last_access_time_enabled": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},

					"container_delete_retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
									Default:  7,
								},
							},
						},
					},
				},
			},
		},

		"queue_properties": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cors_rule": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 5,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"allowed_origins": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"exposed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_methods": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"max_age_in_seconds": {
									Type:     pluginsdk.TypeInt,
									Required: true,
								},
							},
						},
					},
					"logging": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"version": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
								"delete": {
									Type:     pluginsdk.TypeBool,
									Required: true,
								},
								"read": {
									Type:     pluginsdk.TypeBool,
									Required: true,
								},
								"write": {
									Type:     pluginsdk.TypeBool,
									Required: true,
								},
								"retention_policy_days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
								},
							},
						},
					},
					"hour_metrics": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"version": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
								"enabled": {
									Type:     pluginsdk.TypeBool,
									Required: true,
								},
								"include_apis": {
									Type:     pluginsdk.TypeBool,
									Optional: true,
								},
								"retention_policy_days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
								},
							},
						},
					},
					"minute_metrics": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"version": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
								"enabled": {
									Type:     pluginsdk.TypeBool,
									Required: true,
								},
								"include_apis": {
									Type:     pluginsdk.TypeBool,
									Optional: true,
								},
								"retention_policy_days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
								},
							},
						},
					},
				},
			},
		},

		"routing": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"publish_internet_endpoints": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},

					"publish_microsoft_endpoints": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						Default:  false,
					},

					"choice": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
				},
			},
		},

		"share_properties": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cors_rule": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 5,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"allowed_origins": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"exposed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_headers": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"allowed_methods": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 64,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"max_age_in_seconds": {
									Type:     pluginsdk.TypeInt,
									Required: true,
								},
							},
						},
					},

					"retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Type:     pluginsdk.TypeInt,
									Optional: true,
									Default:  7,
								},
							},
						},
					},

					"smb": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"versions": {
									Type:     pluginsdk.TypeSet,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"authentication_types": {
									Type:     pluginsdk.TypeSet,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"kerberos_ticket_encryption_type": {
									Type:     pluginsdk.TypeSet,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"channel_encryption_type": {
									Type:     pluginsdk.TypeSet,
									Optional: true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
							},
						},
					},
				},
			},
		},

		// lintignore:XS003
		"static_website": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"index_document": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
					"error_404_document": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
				},
			},
		},

		"large_file_share_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Computed: true,
		},

		"primary_location": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_location": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_blob_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_blob_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_blob_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_blob_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_queue_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_queue_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_queue_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_queue_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_table_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_table_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_table_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_table_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_web_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_web_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_web_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_web_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_dfs_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_dfs_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_dfs_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_dfs_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_file_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_file_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_file_endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secondary_file_host": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"primary_access_key": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},

		"secondary_access_key": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},

		"primary_connection_string": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},

		"secondary_connection_string": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},

		"primary_blob_connection_string": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},

		"secondary_blob_connection_string": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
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

type AccountV2ToV3 struct{}

func (AccountV2ToV3) Schema() map[string]*pluginsdk.Schema {
	return accountSchemaForV2()
}

func (AccountV2ToV3) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		x, ok := rawState["allow_blob_public_access"]
		if ok {
			rawState["allow_nested_items_to_be_public"] = x
			delete(rawState, "allow_blob_public_access")
		}
		return rawState, nil
	}
}
