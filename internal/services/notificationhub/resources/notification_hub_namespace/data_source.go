// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package notification_hub_namespace

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/notificationhubs/2023-09-01/namespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	notificationhubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/notificationhub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Notification Hub Namespace.",
		Read:        resourceArmDataSourceNotificationHubNamespaceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The Name of the Notification Hub Namespace.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"sku": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the SKU to use for this Notification Hub Namespace.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"enabled": {
					Description: "Whether this Notification Hub Namespace is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"namespace_type": {
					Description: "The Type of Namespace, such as `Messaging` or `NotificationHub`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),

				"servicebus_endpoint": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},
			}
		}),
	}
}

func resourceArmDataSourceNotificationHubNamespaceRead(d *pluginsdk.ResourceData, meta any) error {
	client := notificationhubclient.From(meta).NamespacesClient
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
	d.Set("name", id.NamespaceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(&model.Location))
		if err := d.Set("sku", flattenNotificationHubDataSourceNamespacesSku(&model.Sku)); err != nil {
			return fmt.Errorf("setting `sku`: %+v", err)
		}

		if props := model.Properties; props != nil {
			d.Set("enabled", props.Enabled)
			d.Set("namespace_type", pointer.FromEnum(props.NamespaceType))
			d.Set("servicebus_endpoint", props.ServiceBusEndpoint)
		}

		return d.Set("tags", tags.Flatten(model.Tags))
	}

	return nil
}

func flattenNotificationHubDataSourceNamespacesSku(input *namespaces.Sku) []any {
	outputs := make([]any, 0)
	if input == nil {
		return outputs
	}

	output := map[string]any{
		"name": string(input.Name),
	}
	outputs = append(outputs, output)
	return outputs
}
