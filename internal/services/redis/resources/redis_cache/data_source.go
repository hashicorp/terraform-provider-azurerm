// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redis_cache

import (
	"fmt"
	"strconv"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redis/2024-11-01/redispatchschedules"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redis/2024-11-01/redisresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	redisclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redis/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Redis Cache.",
		Read:        dataSourceRedisCacheRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Redis Cache.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"zones": commonschema.ZonesMultipleComputed(),

				"capacity": {
					Description: "The size of the Redis Cache deployed.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"family": {
					Description: "The SKU family/pricing group used.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku_name": {
					Description: "The SKU of Redis used.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"minimum_tls_version": {
					Description: "The minimum TLS version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"shard_count": {
					Type:     pluginsdk.TypeInt,
					Computed: true,
				},

				"non_ssl_port_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"subnet_id": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"private_static_ip_address": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"redis_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"active_directory_authentication_enabled": {
								Description: "Whether Microsoft Entra (AAD) authentication is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"maxclients": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"maxmemory_delta": {
								Description: "The max-memory delta for this Redis instance.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"maxmemory_reserved": {
								Description: "The value in megabytes reserved for non-cache usage e.g. failover.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"maxmemory_policy": {
								Description: "How Redis will select what to remove when `maxmemory` is reached.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"maxfragmentationmemory_reserved": {
								Description: "Value in megabytes reserved to accommodate for memory fragmentation.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"rdb_backup_enabled": {
								Description: "Whether Backup is Enabled. Only supported on Premium SKUs.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"rdb_backup_frequency": {
								Description: "The Backup Frequency in Minutes. Only supported on Premium SKUs.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"rdb_backup_max_snapshot_count": {
								Description: "The maximum number of snapshots that can be created as a backup.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"rdb_storage_connection_string": {
								Description: "The Connection String to the Storage Account. Only supported for Premium SKUs.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},

							"notify_keyspace_events": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"aof_backup_enabled": {
								Type:     pluginsdk.TypeBool,
								Computed: true,
							},

							"aof_storage_connection_string_0": {
								Type:      pluginsdk.TypeString,
								Computed:  true,
								Sensitive: true,
							},

							"aof_storage_connection_string_1": {
								Type:      pluginsdk.TypeString,
								Computed:  true,
								Sensitive: true,
							},
							"authentication_enabled": {
								Type:     pluginsdk.TypeBool,
								Computed: true,
							},
							"storage_account_subscription_id": {
								Description: "The ID of the Subscription containing the Storage Account.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"data_persistence_authentication_method": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"patch_schedule": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"day_of_week": {
								Description: "The Weekday name for the patch item.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"maintenance_window": {
								Description: "The ISO 8601 timespan which specifies the amount of time the Redis Cache can be updated.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"start_hour_utc": {
								Description: "The Start Hour for maintenance in UTC.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"hostname": {
					Description: "The Hostname of the Redis Instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"port": {
					Description: "The non-SSL Port of the Redis Instance.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"ssl_port": {
					Description: "The SSL Port of the Redis Instance.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"primary_access_key": {
					Description: "The Primary Access Key for the Redis Instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_access_key": {
					Description: "The Secondary Access Key for the Redis Instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_connection_string": {
					Description: "The primary connection string of the Redis Instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_connection_string": {
					Description: "The secondary connection string of the Redis Instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"access_keys_authentication_enabled": {
					Description: "Whether access key authentication is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceRedisCacheRead(d *pluginsdk.ResourceData, meta any) error {
	client := redisclient.From(meta).RedisResourcesClient
	subscriptionId := account.From(meta).SubscriptionId
	patchSchedulesClient := redisclient.From(meta).PatchSchedulesClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := redisresources.NewRediID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.RedisGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	patchScheduleRedisId := redispatchschedules.NewRediID(id.SubscriptionId, id.ResourceGroupName, id.RedisName)
	schedule, err := patchSchedulesClient.PatchSchedulesGet(ctx, patchScheduleRedisId)
	if err != nil {
		if !response.WasNotFound(schedule.HttpResponse) {
			return fmt.Errorf("obtaining patch schedules for %s: %+v", id, err)
		}
	}
	var patchSchedule []any
	if model := schedule.Model; model != nil {
		patchSchedule = flattenRedisPatchSchedules(*schedule.Model)
	}

	keys, err := client.RedisListKeys(ctx, id)
	if err != nil {
		return fmt.Errorf("listing keys for %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		d.Set("zones", zones.FlattenUntyped(model.Zones))

		props := model.Properties
		sku := props.Sku
		d.Set("capacity", sku.Capacity)
		d.Set("family", sku.Family)
		d.Set("sku_name", sku.Name)

		d.Set("ssl_port", props.SslPort)
		d.Set("hostname", props.HostName)
		minimumTlsVersion := string(redisresources.TlsVersionOnePointTwo)
		if props.MinimumTlsVersion != nil {
			minimumTlsVersion = string(*props.MinimumTlsVersion)
		}
		d.Set("minimum_tls_version", minimumTlsVersion)
		d.Set("port", props.Port)
		d.Set("non_ssl_port_enabled", props.EnableNonSslPort)

		shardCount := 0
		if props.ShardCount != nil {
			shardCount = int(*props.ShardCount)
		}
		d.Set("shard_count", shardCount)
		d.Set("private_static_ip_address", props.StaticIP)
		subnetId := ""
		if props.SubnetId != nil {
			parsed, err := commonids.ParseSubnetIDInsensitively(*props.SubnetId)
			if err != nil {
				return err
			}

			subnetId = parsed.ID()
		}
		d.Set("subnet_id", subnetId)

		redisConfiguration, err := flattenDataSourceRedisConfiguration(props.RedisConfiguration)
		if err != nil {
			return fmt.Errorf("flattening `redis_configuration`: %+v", err)
		}
		if err := d.Set("redis_configuration", redisConfiguration); err != nil {
			return fmt.Errorf("setting `redis_configuration`: %+v", err)
		}

		enableSslPort := !*props.EnableNonSslPort
		d.Set("primary_connection_string", getRedisConnectionString(*props.HostName, *props.SslPort, *keys.Model.PrimaryKey, enableSslPort))
		d.Set("secondary_connection_string", getRedisConnectionString(*props.HostName, *props.SslPort, *keys.Model.SecondaryKey, enableSslPort))
		d.Set("access_keys_authentication_enabled", !pointer.From(props.DisableAccessKeyAuthentication))

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	if err = d.Set("patch_schedule", patchSchedule); err != nil {
		return fmt.Errorf("setting `patch_schedule`: %+v", err)
	}

	if model := keys.Model; model != nil {
		d.Set("primary_access_key", model.PrimaryKey)
		d.Set("secondary_access_key", model.SecondaryKey)
	}

	return nil
}

func flattenDataSourceRedisConfiguration(input *redisresources.RedisCommonPropertiesRedisConfiguration) ([]any, error) {
	outputs := make(map[string]any)

	if input.AadEnabled != nil {
		a, err := strconv.ParseBool(*input.AadEnabled)
		if err != nil {
			return nil, fmt.Errorf("parsing `aad-enabled` %q: %+v", *input.AadEnabled, err)
		}
		outputs["active_directory_authentication_enabled"] = a
	}

	if input.Maxclients != nil {
		i, err := strconv.Atoi(*input.Maxclients)
		if err != nil {
			return nil, fmt.Errorf("parsing `maxclients` %q: %+v", *input.Maxclients, err)
		}
		outputs["maxclients"] = i
	}
	if input.MaxmemoryDelta != nil {
		i, err := strconv.Atoi(*input.MaxmemoryDelta)
		if err != nil {
			return nil, fmt.Errorf("parsing `maxmemory-delta` %q: %+v", *input.MaxmemoryDelta, err)
		}
		outputs["maxmemory_delta"] = i
	}
	if input.MaxmemoryReserved != nil {
		i, err := strconv.Atoi(*input.MaxmemoryReserved)
		if err != nil {
			return nil, fmt.Errorf("parsing `maxmemory-reserved` %q: %+v", *input.MaxmemoryReserved, err)
		}
		outputs["maxmemory_reserved"] = i
	}
	if input.MaxmemoryPolicy != nil {
		outputs["maxmemory_policy"] = *input.MaxmemoryPolicy
	}

	if input.PreferredDataPersistenceAuthMethod != nil {
		outputs["data_persistence_authentication_method"] = *input.PreferredDataPersistenceAuthMethod
	}

	if input.MaxfragmentationmemoryReserved != nil {
		i, err := strconv.Atoi(*input.MaxfragmentationmemoryReserved)
		if err != nil {
			return nil, fmt.Errorf("parsing `maxfragmentationmemory-reserved` %q: %+v", *input.MaxfragmentationmemoryReserved, err)
		}
		outputs["maxfragmentationmemory_reserved"] = i
	}

	// delta, reserved, enabled, frequency,, count,
	if input.RdbBackupEnabled != nil {
		b, err := strconv.ParseBool(*input.RdbBackupEnabled)
		if err != nil {
			return nil, fmt.Errorf("parsing `rdb-backup-enabled` %q: %+v", *input.RdbBackupEnabled, err)
		}
		outputs["rdb_backup_enabled"] = b
	}
	if input.RdbBackupFrequency != nil {
		i, err := strconv.Atoi(*input.RdbBackupFrequency)
		if err != nil {
			return nil, fmt.Errorf("parsing `rdb-backup-frequency` %q: %+v", *input.RdbBackupFrequency, err)
		}
		outputs["rdb_backup_frequency"] = i
	}
	if input.RdbBackupMaxSnapshotCount != nil {
		i, err := strconv.Atoi(*input.RdbBackupMaxSnapshotCount)
		if err != nil {
			return nil, fmt.Errorf("parsing `rdb-backup-max-snapshot-count` %q: %+v", *input.RdbBackupMaxSnapshotCount, err)
		}
		outputs["rdb_backup_max_snapshot_count"] = i
	}
	if input.RdbStorageConnectionString != nil {
		outputs["rdb_storage_connection_string"] = *input.RdbStorageConnectionString
	}
	outputs["notify_keyspace_events"] = pointer.From(input.NotifyKeyspaceEvents)

	if v := input.AofBackupEnabled; v != nil {
		b, err := strconv.ParseBool(*v)
		if err != nil {
			return nil, fmt.Errorf("parsing `aof-backup-enabled` %q: %+v", *v, err)
		}
		outputs["aof_backup_enabled"] = b
	}
	if input.AofStorageConnectionString0 != nil {
		outputs["aof_storage_connection_string_0"] = *input.AofStorageConnectionString0
	}
	if input.AofStorageConnectionString1 != nil {
		outputs["aof_storage_connection_string_1"] = *input.AofStorageConnectionString1
	}

	// `authnotrequired` is not set for instances launched outside a VNET
	outputs["authentication_enabled"] = true
	if v := input.Authnotrequired; v != nil {
		outputs["authentication_enabled"] = isAuthRequiredAsBool(*v)
	}

	outputs["storage_account_subscription_id"] = pointer.From(input.StorageSubscriptionId)

	return []any{outputs}, nil
}
