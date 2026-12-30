// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_rule

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/helpers"
)

type CdnFrontDoorRuleResourceModel struct {
	Name                    string                                    `tfschema:"name"`
	CdnFrontDoorRuleSetID   string                                    `tfschema:"cdn_frontdoor_rule_set_id"`
	BehaviourOnMatch        string                                    `tfschema:"behaviour_on_match"`
	Order                   int64                                     `tfschema:"order"`
	Actions                 []CdnFrontDoorRuleActionsModel            `tfschema:"actions"`
	Conditions              []helpers.CdnFrontDoorRuleConditionsModel `tfschema:"conditions"`
	CdnFrontDoorRuleSetName string                                    `tfschema:"cdn_frontdoor_rule_set_name"`
}

// CdnFrontDoorRuleActionsModel extends the actions shared with `azurerm_cdn_frontdoor_batch_rule_set` with the
// actions which are only supported by this resource
type CdnFrontDoorRuleActionsModel struct {
	URLRedirect                []helpers.CdnFrontDoorRuleURLRedirectActionModel                `tfschema:"url_redirect"`
	URLRewrite                 []helpers.CdnFrontDoorRuleURLRewriteActionModel                 `tfschema:"url_rewrite"`
	ModifyRequestHeader        []helpers.CdnFrontDoorRuleHeaderActionModel                     `tfschema:"modify_request_header"`
	ModifyResponseHeader       []helpers.CdnFrontDoorRuleHeaderActionModel                     `tfschema:"modify_response_header"`
	RouteConfigurationOverride []helpers.CdnFrontDoorRuleRouteConfigurationOverrideActionModel `tfschema:"route_configuration_override"`
	EdgeAction                 []CdnFrontDoorRuleEdgeActionModel                               `tfschema:"edge_action"`
}

func (a CdnFrontDoorRuleActionsModel) shared() helpers.CdnFrontDoorRuleActionsModel {
	return helpers.CdnFrontDoorRuleActionsModel{
		URLRedirect:                a.URLRedirect,
		URLRewrite:                 a.URLRewrite,
		ModifyRequestHeader:        a.ModifyRequestHeader,
		ModifyResponseHeader:       a.ModifyResponseHeader,
		RouteConfigurationOverride: a.RouteConfigurationOverride,
	}
}

type CdnFrontDoorRuleEdgeActionModel struct {
	CdnFrontDoorEdgeActionId string `tfschema:"cdn_frontdoor_edge_action_id"`
	InvocationPoint          string `tfschema:"invocation_point"`
}

func (c Resource) ModelObject() any {
	return &CdnFrontDoorRuleResourceModel{}
}
