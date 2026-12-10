// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package traffic_manager_profile

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/trafficmanager/2022-04-01/profiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	trafficmanagerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/trafficmanager/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Traffic Manager Profile.",
		Read:        dataSourceArmTrafficManagerProfileRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Traffic Manager Profile.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"profile_status": {
					Description: "The status of the profile.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"traffic_routing_method": {
					Description: "The algorithm used to route traffic.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"maximum_return": {
					Description: "The amount of endpoints to return for DNS queries to this Profile.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"dns_config": {
					Description: "This block specifies the DNS configuration of the Profile.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"relative_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"ttl": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},
						},
					},
				},

				"monitor_config": {
					Description: "This block specifies the Endpoint monitoring configuration for the Profile.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"expected_status_code_ranges": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"custom_header": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The name of the custom header.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"value": {
											Description: "The value of custom header. Applicable for HTTP and HTTPS protocol.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},

							"protocol": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"port": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"path": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"interval_in_seconds": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"timeout_in_seconds": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"tolerated_number_of_failures": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},
						},
					},
				},

				"fqdn": {
					Description: "The FQDN of the created Profile.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"traffic_view_enabled": {
					Description: "Whether Traffic View is enabled for the Traffic Manager Profile.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceArmTrafficManagerProfileRead(d *pluginsdk.ResourceData, meta any) error {
	client := trafficmanagerclient.From(meta).ProfilesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := profiles.NewTrafficManagerProfileID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}
	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		if profile := model.Properties; profile != nil {
			profileStatus := ""
			if profile.ProfileStatus != nil {
				profileStatus = string(*profile.ProfileStatus)
			}
			d.Set("profile_status", profileStatus)
			trafficRoutingMethod := ""
			if profile.TrafficRoutingMethod != nil {
				trafficRoutingMethod = string(*profile.TrafficRoutingMethod)
			}
			d.Set("traffic_routing_method", trafficRoutingMethod)
			d.Set("maximum_return", profile.MaxReturn)

			d.Set("dns_config", flattenAzureRMTrafficManagerProfileDNSConfig(profile.DnsConfig))
			d.Set("monitor_config", flattenAzureRMTrafficManagerProfileMonitorConfig(profile.MonitorConfig))

			trafficViewEnabled := false
			if profile.TrafficViewEnrollmentStatus != nil {
				trafficViewEnabled = *profile.TrafficViewEnrollmentStatus == profiles.TrafficViewEnrollmentStatusEnabled
			}
			d.Set("traffic_view_enabled", trafficViewEnabled)

			// fqdn is actually inside DNSConfig, inlined for simpler reference
			if dns := profile.DnsConfig; dns != nil {
				d.Set("fqdn", dns.Fqdn)
			}
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
