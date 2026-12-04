// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package firewall

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/azurefirewalls"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/firewall/validate"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Azure Firewall.",
		Read:        firewallDataSourceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description:  "The name of the Azure Firewall.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.FirewallName,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			"location": commonschema.LocationComputed(),

			"sku_name": {
				Description: "The SKU name of the Azure Firewall.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"sku_tier": {
				Description: "The SKU tier of the Azure Firewall.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"autoscale_configuration": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"min_capacity": {
							Type:     pluginsdk.TypeInt,
							Computed: true,
						},
						"max_capacity": {
							Type:     pluginsdk.TypeInt,
							Computed: true,
						},
					},
				},
			},

			"firewall_policy_id": {
				Description: "The ID of the Firewall Policy applied to the Azure Firewall.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"ip_configuration": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"name": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},
						"subnet_id": {
							Description: "The ID of the Subnet where the Azure Firewall is deployed.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"public_ip_address_id": {
							Description: "The ID of the Public IP address of the Azure Firewall.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"private_ip_address": {
							Description: "The Private IP Address of the Azure Firewall.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"management_ip_configuration": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"name": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},
						"subnet_id": {
							Description: "The ID of the Subnet where the Azure Firewall is deployed.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"public_ip_address_id": {
							Description: "The ID of the Public IP address of the Azure Firewall.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"private_ip_address": {
							Description: "The Private IP Address of the Azure Firewall.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"threat_intel_mode": {
				Description: "The operation mode for threat intelligence-based filtering.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"dns_servers": {
				Description: "The list of DNS servers that the Azure Firewall will direct DNS traffic to for name resolution.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"dns_proxy_enabled": {
				Description: "Whether DNS proxy is enabled. It will forward DNS requests to the DNS servers when it is `true`.",
				Type:        pluginsdk.TypeBool,
				Optional:    true,
				Computed:    true, // azignore:AZS007 - pre-existing violation
			},

			"virtual_hub": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"virtual_hub_id": {
							Description: "The ID of the Virtual Hub where the Azure Firewall resides in.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"public_ip_count": {
							Description: "The number of public IPs assigned to the Azure Firewall.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},
						"public_ip_addresses": {
							Description: "The list of public IP addresses associated with the Azure Firewall.",
							Type:        pluginsdk.TypeList,
							Computed:    true,
							Elem: &pluginsdk.Schema{
								Type: pluginsdk.TypeString,
							},
						},
						"private_ip_address": {
							Description: "The private IP address associated with the Azure Firewall.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"zones": commonschema.ZonesMultipleComputed(),

			"tags": commonschema.TagsDataSource(),
		},
	}
}

func firewallDataSourceRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).AzureFirewalls
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := azurefirewalls.NewAzureFirewallID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	read, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(read.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.AzureFirewallName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := read.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		d.Set("zones", zones.FlattenUntyped(model.Zones))

		if props := model.Properties; props != nil {
			if err := d.Set("ip_configuration", flattenFirewallIPConfigurations(props.IPConfigurations)); err != nil {
				return fmt.Errorf("setting `ip_configuration`: %+v", err)
			}
			managementIPConfigs := make([]any, 0)
			if props.ManagementIPConfiguration != nil {
				managementIPConfigs = flattenFirewallIPConfigurations(&[]azurefirewalls.AzureFirewallIPConfiguration{
					*props.ManagementIPConfiguration,
				})
			}
			if err := d.Set("management_ip_configuration", managementIPConfigs); err != nil {
				return fmt.Errorf("setting `management_ip_configuration`: %+v", err)
			}

			d.Set("threat_intel_mode", pointer.FromEnum(props.ThreatIntelMode))

			dnsProxyEnabled, dnsServers := flattenFirewallAdditionalProperty(props.AdditionalProperties)
			if err := d.Set("dns_proxy_enabled", dnsProxyEnabled); err != nil {
				return fmt.Errorf("setting `dns_proxy_enabled`: %+v", err)
			}
			if err := d.Set("dns_servers", dnsServers); err != nil {
				return fmt.Errorf("setting `dns_servers`: %+v", err)
			}

			if policy := props.FirewallPolicy; policy != nil {
				d.Set("firewall_policy_id", policy.Id)
			}

			if err := d.Set("autoscale_configuration", flattenFirewallAutoscaleConfiguration(props.AutoscaleConfiguration)); err != nil {
				return fmt.Errorf("setting `autoscale_configuration`: %+v", err)
			}

			if sku := props.Sku; sku != nil {
				d.Set("sku_name", pointer.FromEnum(sku.Name))
				d.Set("sku_tier", pointer.FromEnum(sku.Tier))
			}

			if err := d.Set("virtual_hub", flattenFirewallVirtualHubSetting(props)); err != nil {
				return fmt.Errorf("setting `virtual_hub`: %+v", err)
			}
		}

		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}
