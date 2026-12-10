// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventhub/2024-01-01/eventhubs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	eventhubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing EventHub.",
		Read:        dataSourceEventHubRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of this EventHub.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"namespace_name": {
					Description: "The name of the EventHub Namespace where the EventHub exists.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"partition_count": {
					Description: "The number of partitions in the EventHub.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"partition_ids": {
					Description: "The identifiers for the partitions of this EventHub.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},
			}
		}),
	}
}

func dataSourceEventHubRead(d *pluginsdk.ResourceData, meta any) error {
	client := eventhubclient.From(meta).EventHubsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := eventhubs.NewEventhubID(subscriptionId, d.Get("resource_group_name").(string), d.Get("namespace_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.EventhubName)
	d.Set("namespace_name", id.NamespaceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil && model.Properties != nil {
		d.Set("partition_count", model.Properties.PartitionCount)
		d.Set("partition_ids", model.Properties.PartitionIds)
	}

	return nil
}
