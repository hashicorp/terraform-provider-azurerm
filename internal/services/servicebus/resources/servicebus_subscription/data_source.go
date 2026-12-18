// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_subscription

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/subscriptions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/topics"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	servicebusclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/servicebus/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing ServiceBus Subscription.",
		Read:        dataSourceServiceBusSubscriptionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the ServiceBus Subscription.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"topic_id": {
					Description:  "The ID of the ServiceBus Topic where the Service Bus Subscription exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: topics.ValidateTopicID,
				},

				"auto_delete_on_idle": {
					Description: "The idle interval after which the Subscription is automatically deleted.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_message_ttl": {
					Description: "This is the duration after which the message expires, starting from when the message is sent to Service Bus. This is the default value used when TimeToLive is not set on a message itself.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"lock_duration": {
					Description: "The lock duration for the subscription.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"dead_lettering_on_message_expiration": {
					Description: "Whether the Service Bus Subscription has dead letter support when a message expires.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"dead_lettering_on_filter_evaluation_error": {
					Description: "Whether the Service Bus Subscription has dead letter support on filter evaluation exceptions.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"batched_operations_enabled": {
					Description: "Whether batched operations are enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"max_delivery_count": {
					Description: "The maximum number of deliveries.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"requires_session": {
					Description: "Whether this ServiceBus Subscription supports session.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"forward_to": {
					Description: "The name of a ServiceBus Queue or ServiceBus Topic where messages are automatically forwarded.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"forward_dead_lettered_messages_to": {
					Description: "The name of a Queue or Topic to automatically forward Dead Letter messages to.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceServiceBusSubscriptionRead(d *pluginsdk.ResourceData, meta any) error {
	client := servicebusclient.From(meta).SubscriptionsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	var rgName string
	var nsName string
	var topicName string
	if v, ok := d.Get("topic_id").(string); ok && v != "" {
		topicId, err := subscriptions.ParseTopicID(v)
		if err != nil {
			return err
		}
		rgName = topicId.ResourceGroupName
		nsName = topicId.NamespaceName
		topicName = topicId.TopicName
	}

	id := subscriptions.NewSubscriptions2ID(subscriptionId, rgName, nsName, topicName, d.Get("name").(string))
	existing, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(existing.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := existing.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("auto_delete_on_idle", props.AutoDeleteOnIdle)
			d.Set("default_message_ttl", props.DefaultMessageTimeToLive)
			d.Set("lock_duration", props.LockDuration)
			d.Set("dead_lettering_on_message_expiration", props.DeadLetteringOnMessageExpiration)
			d.Set("dead_lettering_on_filter_evaluation_error", props.DeadLetteringOnFilterEvaluationExceptions)
			d.Set("batched_operations_enabled", props.EnableBatchedOperations)
			d.Set("requires_session", props.RequiresSession)
			d.Set("forward_dead_lettered_messages_to", props.ForwardDeadLetteredMessagesTo)
			d.Set("forward_to", props.ForwardTo)

			maxDeliveryCount := 0
			if props.MaxDeliveryCount != nil {
				maxDeliveryCount = int(*props.MaxDeliveryCount)
			}

			d.Set("max_delivery_count", maxDeliveryCount)
		}
	}

	return nil
}
