// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_share

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datashare/2019-11-01/account"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datashare/2019-11-01/share"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datashare/2019-11-01/synchronizationsetting"
	clientsaccount "github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	datashareclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datashare/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datashare/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Data Share.",
		Read:        dataSourceDataShareRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this Data Share.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ShareName(),
				},

				"account_id": {
					Description:  "The ID of the Data Share Account in which the Data Share is created.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: account.ValidateAccountID,
				},

				"kind": {
					Description: "The kind of the Data Share.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"description": {
					Description: "The description of the Data Share.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"snapshot_schedule": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the snapshot schedule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"recurrence": {
								Description: "The interval of the synchronization with the source data.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"start_time": {
								Description: "The synchronization with the source data's start time.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"terms": {
					Description: "The terms of the Data Share.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceDataShareRead(d *pluginsdk.ResourceData, meta any) error {
	client := datashareclient.From(meta).SharesClient
	subscriptionId := clientsaccount.From(meta).SubscriptionId
	syncClient := datashareclient.From(meta).SynchronizationClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	accountId, err := account.ParseAccountID(d.Get("account_id").(string))
	if err != nil {
		return err
	}

	id := share.NewShareID(subscriptionId, accountId.ResourceGroupName, accountId.AccountName, name)

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", name)
	d.Set("account_id", accountId.ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("kind", pointer.FromEnum(props.ShareKind))
			d.Set("description", props.Description)
			d.Set("terms", props.Terms)
		}
	}

	settings := make([]synchronizationsetting.ScheduledSynchronizationSetting, 0)
	snapshotSchedules, err := syncClient.ListByShareComplete(ctx, synchronizationsetting.NewShareID(id.SubscriptionId, id.ResourceGroupName, id.AccountName, id.ShareName))
	if err != nil {
		return fmt.Errorf("listing snapshot schedules for %s: %+v", id, err)
	}
	for _, item := range snapshotSchedules.Items {
		if s, ok := item.(synchronizationsetting.ScheduledSynchronizationSetting); ok {
			settings = append(settings, s)
		}
	}

	if err := d.Set("snapshot_schedule", flattenDataShareDataSourceSnapshotSchedule(settings)); err != nil {
		return fmt.Errorf("setting `snapshot_schedule`: %+v", err)
	}

	return nil
}

func flattenDataShareDataSourceSnapshotSchedule(input []synchronizationsetting.ScheduledSynchronizationSetting) []any {
	output := make([]any, 0)

	for _, setting := range input {
		props := setting.Properties
		output = append(output, map[string]any{
			"name":       pointer.From(props.UserName),
			"recurrence": string(props.RecurrenceInterval),
			"start_time": props.SynchronizationTime,
		})
	}

	return output
}
