// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_rule_set

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/profiles"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/rulesets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Front Door (standard/premium) Rule Set.",
		Read:        dataSourceCdnFrontDoorRuleSetRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Front Door Rule Set to retrieve.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorRuleSetName,
				},

				"profile_name": {
					Description:  "The name of the Front Door Profile where this Front Door Rule Set exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"cdn_frontdoor_profile_id": {
					Description: "The ID of the Front Door Profile within which this Front Door Rule Set exists.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceCdnFrontDoorRuleSetRead(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).FrontDoorRuleSetsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := rulesets.NewRuleSetID(subscriptionId, d.Get("resource_group_name").(string), d.Get("profile_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if resp.Model != nil && resp.Model.Properties != nil && pointer.From(resp.Model.Properties.BatchMode) {
		return fmt.Errorf("%s was provisioned using batch mode, and cannot be read by this data source, use `azurerm_cdn_frontdoor_batch_rule_set` instead", id)
	}

	d.SetId(id.ID())
	d.Set("name", id.RuleSetName)
	d.Set("profile_name", id.ProfileName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("cdn_frontdoor_profile_id", profiles.NewProfileID(subscriptionId, id.ResourceGroupName, id.ProfileName).ID())

	return nil
}
