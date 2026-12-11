// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package user_assigned_identity

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	managedidentityclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedidentity/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing User Assigned Identity.",
		Read:        dataSourceArmUserAssignedIdentityRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the User Assigned Identity.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringLenBetween(3, 128),
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"principal_id": {
					Description: "The Service Principal ID of the User Assigned Identity.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"client_id": {
					Description: "The Client ID of the User Assigned Identity.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tenant_id": {
					Description: "The Tenant ID of the User Assigned Identity.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"isolation_scope": {
					Description: "The isolation scope for the User Assigned Identity.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceArmUserAssignedIdentityRead(d *pluginsdk.ResourceData, meta any) error {
	client := managedidentityclient.From(meta).V20241130.Identities
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewUserAssignedIdentityID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.UserAssignedIdentitiesGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		if props := model.Properties; props != nil {
			d.Set("client_id", props.ClientId)
			d.Set("principal_id", props.PrincipalId)
			d.Set("tenant_id", props.TenantId)
			d.Set("isolation_scope", pointer.FromEnum(props.IsolationScope))
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
