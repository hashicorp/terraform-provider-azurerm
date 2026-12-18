// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_profile

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/profiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Front Door (standard/premium) Profile.",
		Read:        dataSourceCdnFrontDoorProfileRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Front Door Profile.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"response_timeout_seconds": {
					Description: "The maximum response timeout in seconds.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"sku_name": {
					Description: "The SKU for this Front Door Profile.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"log_scrubbing_rule": {
					Type:     pluginsdk.TypeSet,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"match_variable": {
								Description: "The variable that is scrubbed from the logs.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"tags": commonschema.TagsDataSource(),

				"resource_guid": {
					Description: "The UUID of the Front Door Profile which will be sent in the HTTP Header as the `X-Azure-FDID` attribute.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceCdnFrontDoorProfileRead(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).FrontDoorProfilesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := profiles.NewProfileID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("name", id.ProfileName)
		d.Set("resource_group_name", id.ResourceGroupName)

		if skuName := model.Sku.Name; skuName != nil {
			d.Set("sku_name", pointer.FromEnum(skuName))
		}

		if identity, err := identity.FlattenLegacySystemAndUserAssignedMap(model.Identity); err == nil {
			d.Set("identity", identity)
		}

		if props := model.Properties; props != nil {
			d.Set("response_timeout_seconds", int(pointer.From(props.OriginResponseTimeoutSeconds)))

			// whilst this is returned in the API as FrontDoorID other resources refer to
			// this as the Resource GUID, so we will for consistency
			d.Set("resource_guid", pointer.From(props.FrontDoorId))

			if err := d.Set("log_scrubbing_rule", flattenCdnFrontDoorProfileLogScrubbingRules(props.LogScrubbing)); err != nil {
				return fmt.Errorf("setting `log_scrubbing_rule`: %+v", err)
			}
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
