// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_namespace

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/namespaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/namespacesauthorizationrule"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	servicebusclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/servicebus/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing ServiceBus Namespace.",
		Read:        dataSourceServiceBusNamespaceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the ServiceBus Namespace.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": {
					Description: "The location of the Resource Group in which the ServiceBus Namespace exists.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku": {
					Description: "The Tier used for the ServiceBus Namespace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"capacity": {
					Description: "The capacity of the ServiceBus Namespace.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"premium_messaging_partitions": {
					Description: "The messaging partitions of the ServiceBus Namespace.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"default_primary_connection_string": {
					Description: "The primary connection string for the authorization rule `RootManageSharedAccessKey`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"default_secondary_connection_string": {
					Description: "The secondary connection string for the authorization rule `RootManageSharedAccessKey`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"default_primary_key": {
					Description: "The primary access key for the authorization rule `RootManageSharedAccessKey`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"default_secondary_key": {
					Description: "The secondary access key for the authorization rule `RootManageSharedAccessKey`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"endpoint": {
					Description: "The URL to access the ServiceBus Namespace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceServiceBusNamespaceRead(d *pluginsdk.ResourceData, meta any) error {
	client := servicebusclient.From(meta).NamespacesClient
	namespaceAuthClient := servicebusclient.From(meta).NamespacesAuthClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := namespaces.NewNamespaceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		if sku := model.Sku; sku != nil {
			d.Set("sku", string(sku.Name))
			d.Set("capacity", sku.Capacity)
		}

		if props := model.Properties; props != nil {
			d.Set("premium_messaging_partitions", props.PremiumMessagingPartitions)
			d.Set("endpoint", props.ServiceBusEndpoint)
		}
	}

	authRuleId := namespacesauthorizationrule.NewAuthorizationRuleID(id.SubscriptionId, id.ResourceGroupName, id.NamespaceName, serviceBusNamespaceDefaultAuthorizationRule)

	keys, err := namespaceAuthClient.NamespacesListKeys(ctx, authRuleId)
	if err != nil {
		log.Printf("[WARN] listing default keys for %s: %+v", id, err)
	} else {
		if keysModel := keys.Model; keysModel != nil {
			d.Set("default_primary_connection_string", keysModel.PrimaryConnectionString)
			d.Set("default_secondary_connection_string", keysModel.SecondaryConnectionString)
			d.Set("default_primary_key", keysModel.PrimaryKey)
			d.Set("default_secondary_key", keysModel.SecondaryKey)
		}
	}

	return nil
}
