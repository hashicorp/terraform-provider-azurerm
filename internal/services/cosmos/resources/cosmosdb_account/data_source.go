// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_account

import (
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2024-08-15/cosmosdb"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cosmosclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cosmos/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing CosmosDB (formally DocumentDB) Account.",
		Read:        dataSourceCosmosDbAccountRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description: "The name of the CosmosDB Account.",
				Type:        pluginsdk.TypeString,
				Required:    true,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			"location": commonschema.LocationComputed(),

			"tags": commonschema.TagsDataSource(),

			"offer_type": {
				Description: "The Offer Type to be used by this CosmosDB Account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"kind": {
				Description: "The Kind of the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"ip_range_filter": {
				Description: "A list of IP ranges associated with this CosmosDB account.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"free_tier_enabled": {
				Description: "Whether the Free Tier pricing option is enabled for this CosmosDB Account. You can have up to one free tier Azure Cosmos DB account per Azure subscription.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"automatic_failover_enabled": {
				Description: "Whether automatic failover is enabled for this CosmosDB Account.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"consistency_policy": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"consistency_level": {
							Description: "The consistency level used by this CosmosDB Account.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"max_interval_in_seconds": {
							Description: "The amount of staleness in seconds tolerated by the CosmosDB Account.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"max_staleness_prefix": {
							Description: "The number of stale requests tolerated by the CosmosDB Account.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},
					},
				},
			},

			"geo_location": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"id": {
							Description: "The ID of the location.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"location": {
							Description: "The name of the Azure region hosting replicated data.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"failover_priority": {
							Description: "The location's failover priority.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},
					},
				},
			},

			"capabilities": {
				Description: "Capabilities enabled on this Cosmos DB account.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"name": {
							Description: "The name of the capability.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"is_virtual_network_filter_enabled": {
				Description: "Whether Virtual Network filtering is enabled for this Cosmos DB account.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"virtual_network_rule": {
				Description: "Subnets that are allowed to access this CosmosDB account.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"id": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},
					},
				},
			},

			"key_vault_key_id": {
				Description: "The Key Vault Key URI for CMK encryption.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"multiple_write_locations_enabled": {
				Description: "Whether multiple write locations are enabled for this Cosmos DB account.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"endpoint": {
				Description: "The endpoint used to connect to the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"read_endpoints": {
				Description: "A list of read endpoints available for this CosmosDB account.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"write_endpoints": {
				Description: "A list of write endpoints available for this CosmosDB account.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"primary_key": {
				Description: "The primary key for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_key": {
				Description: "The secondary key for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_readonly_key": {
				Description: "The primary read-only Key for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_readonly_key": {
				Description: "The secondary read-only key for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_sql_connection_string": {
				Description: "The primary SQL connection string for the CosmosDB Account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_sql_connection_string": {
				Description: "The secondary SQL connection string for the CosmosDB Account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_readonly_sql_connection_string": {
				Description: "The primary read-only SQL connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_readonly_sql_connection_string": {
				Description: "The secondary read-only SQL connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_mongodb_connection_string": {
				Description: "The primary Mongodb connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_mongodb_connection_string": {
				Description: "The secondary Mongodb connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_readonly_mongodb_connection_string": {
				Description: "The primary readonly Mongodb connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_readonly_mongodb_connection_string": {
				Description: "The secondary readonly Mongodb connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_cassandra_connection_string": {
				Description: "The primary Cassandra connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_cassandra_connection_string": {
				Description: "The secondary Cassandra connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"primary_readonly_cassandra_connection_string": {
				Description: "The primary readonly Cassandra connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"secondary_readonly_cassandra_connection_string": {
				Description: "The secondary readonly Cassandra connection string for the CosmosDB account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},
		},
	}
}

func dataSourceCosmosDbAccountRead(d *pluginsdk.ResourceData, meta any) error {
	client := cosmosclient.From(meta).CosmosDBClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := cosmosdb.NewDatabaseAccountID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.DatabaseAccountsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("making Read request on %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("name", model.Name)
		d.Set("resource_group_name", id.ResourceGroupName)

		d.Set("location", location.NormalizeNilable(model.Location))
		d.Set("kind", pointer.FromEnum(model.Kind))

		if props := model.Properties; props != nil {
			d.Set("offer_type", pointer.FromEnum(props.DatabaseAccountOfferType))
			d.Set("ip_range_filter", common.CosmosDBIpRulesToIpRangeFilter(props.IPRules))
			d.Set("endpoint", props.DocumentEndpoint)
			d.Set("is_virtual_network_filter_enabled", props.IsVirtualNetworkFilterEnabled)
			d.Set("free_tier_enabled", props.EnableFreeTier)
			d.Set("automatic_failover_enabled", props.EnableAutomaticFailover)
			d.Set("multiple_write_locations_enabled", props.EnableMultipleWriteLocations)

			if v := props.KeyVaultKeyUri; v != nil {
				d.Set("key_vault_key_id", v)
			}

			if err = d.Set("consistency_policy", flattenAzureRmCosmosDBAccountConsistencyPolicy(props.ConsistencyPolicy)); err != nil {
				return fmt.Errorf("setting `consistency_policy`: %+v", err)
			}

			locations := make([]map[string]any, len(*props.FailoverPolicies))

			// the original procedure leads to a sorted locations slice by using failover priority as index
			// sort `geo_locations` by failover priority if we found priorities were not within limitation.
			if anyUnexpectedFailoverPriority(*props.FailoverPolicies) {
				policies := *props.FailoverPolicies
				sort.Slice(policies, func(i, j int) bool {
					return *policies[i].FailoverPriority < *policies[j].FailoverPriority
				})
				for i, l := range policies {
					locations[i] = map[string]any{
						"id":                *l.Id,
						"location":          location.NormalizeNilable(l.LocationName),
						"failover_priority": int(*l.FailoverPriority),
					}
				}
			} else {
				for _, l := range *props.FailoverPolicies {
					locations[*l.FailoverPriority] = map[string]any{
						"id":                *l.Id,
						"location":          location.NormalizeNilable(l.LocationName),
						"failover_priority": int(*l.FailoverPriority),
					}
				}
			}
			if err = d.Set("geo_location", locations); err != nil {
				return fmt.Errorf("setting `geo_location`: %+v", err)
			}

			if err = d.Set("capabilities", flattenAzureRmCosmosDBAccountCapabilitiesAsList(props.Capabilities)); err != nil {
				return fmt.Errorf("setting `capabilities`: %+v", err)
			}

			if err = d.Set("virtual_network_rule", flattenAzureRmCosmosDBAccountVirtualNetworkRulesAsList(props.VirtualNetworkRules)); err != nil {
				return fmt.Errorf("setting `virtual_network_rule`: %+v", err)
			}

			readEndpoints := make([]string, 0)
			if locations := props.ReadLocations; locations != nil {
				for _, l := range *locations {
					if l.DocumentEndpoint == nil {
						continue
					}

					readEndpoints = append(readEndpoints, *l.DocumentEndpoint)
				}
			}
			if err := d.Set("read_endpoints", readEndpoints); err != nil {
				return fmt.Errorf("setting `read_endpoints`: %+v", err)
			}

			writeEndpoints := make([]string, 0)
			if locations := props.WriteLocations; locations != nil {
				for _, l := range *locations {
					if l.DocumentEndpoint == nil {
						continue
					}

					writeEndpoints = append(writeEndpoints, *l.DocumentEndpoint)
				}
			}
			if err := d.Set("write_endpoints", writeEndpoints); err != nil {
				return fmt.Errorf("setting `write_endpoints`: %+v", err)
			}
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	keys, err := client.DatabaseAccountsListKeys(ctx, id)
	if err != nil {
		log.Printf("[ERROR] Unable to List Write keys for %s: %s", id, err)
	} else {
		if model := keys.Model; model != nil {
			d.Set("primary_key", model.PrimaryMasterKey)
			d.Set("secondary_key", model.SecondaryMasterKey)
		}
	}

	readonlyKeys, err := client.DatabaseAccountsListReadOnlyKeys(ctx, id)
	if err != nil {
		log.Printf("[ERROR] Unable to List read-only keys for %s: %s", id, err)
	} else {
		if model := readonlyKeys.Model; model != nil {
			d.Set("primary_readonly_key", model.PrimaryReadonlyMasterKey)
			d.Set("secondary_readonly_key", model.SecondaryReadonlyMasterKey)
		}
	}

	connStringResp, err := client.DatabaseAccountsListConnectionStrings(ctx, id)
	if err != nil {
		if response.WasNotFound(keys.HttpResponse) {
			log.Printf("[DEBUG] Connection Strings were not found for CosmosDB Account %q (Resource Group %q) - removing from state!", id.DatabaseAccountName, id.ResourceGroupName)
		} else {
			log.Printf("[ERROR] Unable to List connection strings for CosmosDB Account %s: %s", id.DatabaseAccountName, err)
		}
	} else {
		if model := connStringResp.Model; model != nil {
			var connStrings []string
			if model.ConnectionStrings != nil {
				connStrings = make([]string, len(*model.ConnectionStrings))
				for i, v := range *model.ConnectionStrings {
					connStrings[i] = *v.ConnectionString
					if propertyName, propertyExists := connStringPropertyMap[*v.Description]; propertyExists {
						d.Set(propertyName, v.ConnectionString) // lintignore:R001
					}
				}
			}
		}
	}
	return nil
}

func anyUnexpectedFailoverPriority(failoverPolicies []cosmosdb.FailoverPolicy) bool {
	size := len(failoverPolicies)
	for _, policy := range failoverPolicies {
		if int(*policy.FailoverPriority) > size-1 {
			return true
		}
	}
	return false
}

func flattenAzureRmCosmosDBAccountCapabilitiesAsList(capabilities *[]cosmosdb.Capability) *[]map[string]any {
	slice := make([]map[string]any, 0)

	for _, c := range *capabilities {
		if v := c.Name; v != nil {
			e := map[string]any{
				"name": *v,
			}
			slice = append(slice, e)
		}
	}

	return &slice
}

func flattenAzureRmCosmosDBAccountVirtualNetworkRulesAsList(rules *[]cosmosdb.VirtualNetworkRule) []map[string]any {
	if rules == nil {
		return []map[string]any{}
	}

	virtualNetworkRules := make([]map[string]any, len(*rules))
	for i, r := range *rules {
		virtualNetworkRules[i] = map[string]any{
			"id": *r.Id,
		}
	}
	return virtualNetworkRules
}
