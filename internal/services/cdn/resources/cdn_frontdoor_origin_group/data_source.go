// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_origin_group

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afdorigingroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Front Door (standard/premium) Origin Group.",
		Read:        dataSourceCdnFrontDoorOriginGroupRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description:  "The name of the Front Door Origin Group.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.FrontDoorOriginGroupName,
			},

			"profile_name": {
				Description:  "The name of the Front Door Profile within which Front Door Origin Group exists.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.FrontDoorName,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			// Computed
			"cdn_frontdoor_profile_id": {
				Description: "The ID of the Front Door Profile within which this Front Door Origin Group exists.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"authentication": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"type": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},

						"scope": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},

						"user_assigned_identity_id": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},
					},
				},
			},

			"health_probe": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"interval_in_seconds": {
							Description: "The number of seconds between health probes.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},
						"path": {
							Description: "The path relative to the origin that is used to determine the health of the origin.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"protocol": {
							Description: "The protocol to use for health probe.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"request_type": {
							Description: "The type of health probe request that is made.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"load_balancing": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"additional_latency_in_milliseconds": {
							Description: "The additional latency in milliseconds for probes to fall into the lowest latency bucket.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"sample_size": {
							Description: "The number of samples to consider for load balancing decisions.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"successful_samples_required": {
							Description: "The number of samples within the sample period that must succeed.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},
					},
				},
			},

			"restore_traffic_time_to_healed_or_new_endpoint_in_minutes": {
				Type:     pluginsdk.TypeInt,
				Computed: true,
			},

			"session_affinity_enabled": {
				Description: "Whether session affinity is enabled on this host.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},
		},
	}
}

func dataSourceCdnFrontDoorOriginGroupRead(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).FrontDoorOriginGroupsClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := afdorigingroups.NewOriginGroupID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("profile_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.OriginGroupName)
	d.Set("profile_name", id.ProfileName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("cdn_frontdoor_profile_id", afdorigingroups.NewProfileID(id.SubscriptionId, id.ResourceGroupName, id.ProfileName).ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			authentication, err := flattenCdnFrontDoorOriginGroupAuthentication(props.Authentication)
			if err != nil {
				return fmt.Errorf("flattening `authentication`: %+v", err)
			}

			if err := d.Set("authentication", authentication); err != nil {
				return fmt.Errorf("setting `authentication`: %+v", err)
			}

			if err := d.Set("health_probe", flattenCdnFrontDoorOriginGroupHealthProbeParameters(props.HealthProbeSettings)); err != nil {
				return fmt.Errorf("setting `health_probe`: %+v", err)
			}

			if err := d.Set("load_balancing", flattenCdnFrontDoorOriginGroupLoadBalancingSettingsParameters(props.LoadBalancingSettings)); err != nil {
				return fmt.Errorf("setting `load_balancing`: %+v", err)
			}

			d.Set("session_affinity_enabled", pointer.From(props.SessionAffinityState) == afdorigingroups.EnabledStateEnabled)
			d.Set("restore_traffic_time_to_healed_or_new_endpoint_in_minutes", props.TrafficRestorationTimeToHealedOrNewEndpointsInMinutes)
		}
	}

	return nil
}
