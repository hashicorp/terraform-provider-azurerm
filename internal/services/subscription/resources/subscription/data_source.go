// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	subscriptionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/subscription/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Subscription.",
		Read:        dataSourceSubscriptionRead,
		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},
		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"subscription_id": {
					Description: "The ID of the subscription. If this argument is omitted, the subscription ID of the current Azure Resource Manager provider is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because if this is not set, the provider's configured subscription ID is used
					Computed: true,
				},

				"tenant_id": {
					Description: "The subscription tenant ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"display_name": {
					Description: "The subscription display name.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"state": {
					Description: "The subscription state.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"location_placement_id": {
					Description: "The subscription location placement ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"quota_id": {
					Description: "The subscription quota ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"spending_limit": {
					Description: "The subscription spending limit.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceSubscriptionRead(d *pluginsdk.ResourceData, meta any) error {
	groupClient := subscriptionclient.From(meta).SubscriptionsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	subscriptionId := d.Get("subscription_id").(string)
	if subscriptionId == "" {
		subscriptionId = account.From(meta).SubscriptionId
	}

	id := commonids.NewSubscriptionID(subscriptionId)
	resp, err := groupClient.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("subscription_id", model.SubscriptionId)
		d.Set("display_name", model.DisplayName)
		d.Set("tenant_id", model.TenantId)
		d.Set("state", pointer.FromEnum(model.State))
		if props := model.SubscriptionPolicies; props != nil {
			d.Set("location_placement_id", props.LocationPlacementId)
			d.Set("quota_id", props.QuotaId)
			d.Set("spending_limit", pointer.FromEnum(props.SpendingLimit))
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
