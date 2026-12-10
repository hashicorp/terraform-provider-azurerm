// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_queue_authorization_rule

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/queues"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	servicebusclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/servicebus/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/servicebus/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing ServiceBus Queue Authorisation Rule within a ServiceBus Queue.",
		Read:        dataSourceServiceBusQueueAuthorizationRuleRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this ServiceBus Queue Authorisation Rule.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.AuthorizationRuleName(),
				},

				"queue_id": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: queues.ValidateQueueID,
					AtLeastOneOf: []string{"queue_id", "resource_group_name", "namespace_name", "queue_name"},
				},

				"namespace_name": {
					Description:  "The name of the ServiceBus Namespace.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validate.NamespaceName,
					AtLeastOneOf: []string{"queue_id", "resource_group_name", "namespace_name", "queue_name"},
				},

				"queue_name": {
					Description:  "The name of the ServiceBus Queue.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validate.QueueName(),
					AtLeastOneOf: []string{"queue_id", "resource_group_name", "namespace_name", "queue_name"},
				},

				"resource_group_name": {
					Description:  "The name of the Resource Group where the ServiceBus Queue Authorisation Rule exists.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: resourcegroups.ValidateName,
					AtLeastOneOf: []string{"queue_id", "resource_group_name", "namespace_name", "queue_name"},
				},

				"listen": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"send": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"manage": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"primary_key": {
					Description: "The Primary Key for the ServiceBus Queue authorization Rule.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_connection_string": {
					Description: "The Primary Connection String for the ServiceBus Queue authorization Rule.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_key": {
					Description: "The Secondary Key for the ServiceBus Queue authorization Rule.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_connection_string": {
					Description: "The Secondary Connection String for the ServiceBus Queue authorization Rule.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_connection_string_alias": {
					Description: "The alias Primary Connection String for the ServiceBus Namespace, if the namespace is Geo DR paired.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_connection_string_alias": {
					Description: "The alias Secondary Connection String for the ServiceBus Namespace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
			}
		}),
	}
}

func dataSourceServiceBusQueueAuthorizationRuleRead(d *pluginsdk.ResourceData, meta any) error {
	client := servicebusclient.From(meta).QueuesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	var rgName string
	var nsName string
	var queueName string
	if v, ok := d.Get("queue_id").(string); ok && v != "" {
		queueId, err := queues.ParseQueueID(v)
		if err != nil {
			return err
		}
		rgName = queueId.ResourceGroupName
		nsName = queueId.NamespaceName
		queueName = queueId.QueueName
	} else {
		rgName = d.Get("resource_group_name").(string)
		nsName = d.Get("namespace_name").(string)
		queueName = d.Get("queue_name").(string)
	}

	id := queues.NewQueueAuthorizationRuleID(subscriptionId, rgName, nsName, queueName, d.Get("name").(string))
	resp, err := client.GetAuthorizationRule(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.AuthorizationRuleName)
	d.Set("queue_name", id.QueueName)
	d.Set("namespace_name", id.NamespaceName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("queue_id", queues.NewQueueID(id.SubscriptionId, id.ResourceGroupName, id.NamespaceName, id.QueueName).ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			listen, send, manage := flattenQueueAuthorizationRuleRights(&props.Rights)
			d.Set("manage", manage)
			d.Set("listen", listen)
			d.Set("send", send)
		}
	}

	keysResp, err := client.ListKeys(ctx, id)
	if err != nil {
		return fmt.Errorf("listing keys for %s: %+v", id, err)
	}

	if keysModel := keysResp.Model; keysModel != nil {
		d.Set("primary_key", keysModel.PrimaryKey)
		d.Set("primary_connection_string", keysModel.PrimaryConnectionString)
		d.Set("secondary_key", keysModel.SecondaryKey)
		d.Set("secondary_connection_string", keysModel.SecondaryConnectionString)
		d.Set("primary_connection_string_alias", keysModel.AliasPrimaryConnectionString)
		d.Set("secondary_connection_string_alias", keysModel.AliasSecondaryConnectionString)
	}

	return nil
}
