// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_endpoint

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afdendpoints"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Front Door (standard/premium) Endpoint.",
		Read:        dataSourceCdnFrontDoorEndpointRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Front Door Endpoint.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorEndpointName,
				},

				"profile_name": {
					Description:  "The name of the Front Door Profile within which Front Door Endpoint exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"enabled": {
					Description: "Whether this Front Door Endpoint is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"host_name": {
					Description: "The host name of the Front Door Endpoint, in the format `{endpointName}.{dnsZone}` (for example, `contoso.azureedge.net`).",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceCdnFrontDoorEndpointRead(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).AFDEndpointsClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := afdendpoints.NewAfdEndpointID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("profile_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.AfdEndpointName)
	d.Set("profile_name", id.ProfileName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}

		if props := model.Properties; props != nil {
			d.Set("enabled", pointer.From(props.EnabledState) == afdendpoints.EnabledStateEnabled)
			d.Set("host_name", props.HostName)
		}
	}

	return nil
}
