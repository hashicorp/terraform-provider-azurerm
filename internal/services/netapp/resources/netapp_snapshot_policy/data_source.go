// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_snapshot_policy

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/snapshotpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing NetApp Snapshot Policy.",
		Read:        dataSourceNetAppSnapshotPolicyRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the NetApp Snapshot Policy.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SnapshotName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"account_name": {
					Description:  "The name of the NetApp account where the NetApp Snapshot Policy exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.AccountName,
				},

				"enabled": {
					Description: "Whether the NetApp Snapshot Policy is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"hourly_schedule": {
					Description: "Hourly snapshot schedule.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"snapshots_to_keep": {
								Description: "How many hourly snapshots to keep.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"minute": {
								Description: "Minute of the hour that the snapshots will be created.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"daily_schedule": {
					Description: "Daily snapshot schedule.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"snapshots_to_keep": {
								Description: "How many hourly snapshots to keep.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"hour": {
								Description: "Hour of the day that the snapshots will be created.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"minute": {
								Description: "Minute of the hour that the snapshots will be created.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"weekly_schedule": {
					Description: "Weekly snapshot schedule.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"snapshots_to_keep": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"days_of_week": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"hour": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"minute": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},
						},
					},
				},

				"monthly_schedule": {
					Description: "Monthly snapshot schedule.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"snapshots_to_keep": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"days_of_month": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeInt,
								},
							},

							"hour": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},

							"minute": {
								Type:     pluginsdk.TypeInt,
								Computed: true,
							},
						},
					},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceNetAppSnapshotPolicyRead(d *pluginsdk.ResourceData, meta any) error {
	client := netappclient.From(meta).SnapshotPoliciesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := snapshotpolicies.NewSnapshotPolicyID(subscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.SnapshotPolicyName)
	d.Set("account_name", id.NetAppAccountName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(&model.Location))

		props := model.Properties
		d.Set("enabled", props.Enabled)
		if err := d.Set("hourly_schedule", flattenNetAppVolumeSnapshotPolicyHourlySchedule(props.HourlySchedule)); err != nil {
			return fmt.Errorf("setting `hourly_schedule`: %+v", err)
		}
		if err := d.Set("daily_schedule", flattenNetAppVolumeSnapshotPolicyDailySchedule(props.DailySchedule)); err != nil {
			return fmt.Errorf("setting `daily_schedule`: %+v", err)
		}
		if err := d.Set("weekly_schedule", flattenNetAppVolumeSnapshotPolicyWeeklySchedule(props.WeeklySchedule)); err != nil {
			return fmt.Errorf("setting `weekly_schedule`: %+v", err)
		}
		if err := d.Set("monthly_schedule", flattenNetAppVolumeSnapshotPolicyMonthlySchedule(props.MonthlySchedule)); err != nil {
			return fmt.Errorf("setting `monthly_schedule`: %+v", err)
		}
	}

	return nil
}
