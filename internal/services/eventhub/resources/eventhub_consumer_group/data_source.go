// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub_consumer_group

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventhub/2024-01-01/consumergroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	eventhubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Event Hubs Consumer Group within an Event Hub.",
		Read:        EventHubConsumerGroupDataSourceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the EventHub Consumer Group resource.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.Any(
						validate.ValidateEventHubConsumerName(),
						validation.StringInSlice([]string{"$Default"}, false),
					),
				},

				"namespace_name": {
					Description:  "The name of the grandparent EventHub Namespace.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ValidateEventHubNamespaceName(),
				},

				"eventhub_name": {
					Description:  "The name of the EventHub.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ValidateEventHubName(),
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"user_metadata": {
					Description: "The user metadata.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func EventHubConsumerGroupDataSourceRead(d *pluginsdk.ResourceData, meta any) error {
	client := eventhubclient.From(meta).ConsumerGroupClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := consumergroups.NewConsumerGroupID(subscriptionId, d.Get("resource_group_name").(string), d.Get("namespace_name").(string), d.Get("eventhub_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.ConsumerGroupName)
	d.Set("eventhub_name", id.EventhubName)
	d.Set("namespace_name", id.NamespaceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("user_metadata", props.UserMetadata)
		}
	}

	return nil
}
