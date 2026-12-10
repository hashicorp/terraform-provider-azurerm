// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_firewall_policy

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/frontdoor/2025-03-01/webapplicationfirewallpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Front Door (standard/premium) Firewall Policy.",
		Read:        dataSourceCdnFrontDoorFirewallPolicyRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Front Door Firewall Policy.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.FrontDoorFirewallPolicyName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"sku_name": {
					Description: "The SKU's pricing tier for this Front Door Firewall Policy.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"mode": {
					Description: "The Front Door Firewall Policy mode.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"enabled": {
					Description: "The enabled state of the Front Door Firewall Policy.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"js_challenge_cookie_expiration_in_minutes": {
					Description: "The Front Door Firewall Policy JavaScript challenge cookie lifetime in minutes.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"captcha_cookie_expiration_in_minutes": {
					Description: "The Front Door Firewall Policy Captcha cookie lifetime in minutes.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"redirect_url": {
					Description: "The redirect URL for the client.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"frontend_endpoint_ids": {
					Description: "The Front Door Profiles frontend endpoints associated with this Front Door Firewall Policy.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			}
		}),
	}
}

func dataSourceCdnFrontDoorFirewallPolicyRead(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).FrontDoorFirewallPoliciesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	resourceGroup := d.Get("resource_group_name").(string)

	id := webapplicationfirewallpolicies.NewFrontDoorWebApplicationFirewallPolicyID(subscriptionId, resourceGroup, name)

	result, err := client.PoliciesGet(ctx, id)
	if err != nil {
		if response.WasNotFound(result.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := result.Model; model != nil {
		d.Set("name", id.FrontDoorWebApplicationFirewallPolicyName)
		d.Set("resource_group_name", id.ResourceGroupName)
		if sku := model.Sku; sku != nil {
			d.Set("sku_name", pointer.FromEnum(sku.Name))
		}

		if props := model.Properties; props != nil {
			if err := d.Set("frontend_endpoint_ids", helpers.FlattenFrontendEndpointLinkSlice(props.FrontendEndpointLinks)); err != nil {
				return fmt.Errorf("flattening 'frontend_endpoint_ids': %+v", err)
			}

			if policy := props.PolicySettings; policy != nil {
				d.Set("enabled", pointer.From(policy.EnabledState) == webapplicationfirewallpolicies.PolicyEnabledStateEnabled)
				d.Set("mode", pointer.From(policy.Mode))
				d.Set("redirect_url", policy.RedirectURL)

				if policy.JavascriptChallengeExpirationInMinutes != nil {
					d.Set("js_challenge_cookie_expiration_in_minutes", int(pointer.From(policy.JavascriptChallengeExpirationInMinutes)))
				}

				if policy.CaptchaExpirationInMinutes != nil {
					d.Set("captcha_cookie_expiration_in_minutes", int(pointer.From(policy.CaptchaExpirationInMinutes)))
				}
			}
		}
	}

	return nil
}
