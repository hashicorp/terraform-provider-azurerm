// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_rule

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afdorigingroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/rules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (c Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Front Door Rule.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: helpers.ValidateCdnFrontDoorRuleName,
		},

		"cdn_frontdoor_rule_set_id": {
			Description:  "The resource ID of the Front Door Rule Set for this Front Door Rule.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: rules.ValidateRuleSetID,
		},

		"behaviour_on_match": {
			Description:  "The behaviour on a condition match.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(rules.MatchProcessingBehaviorContinue),
			ValidateFunc: validation.StringInSlice(rules.PossibleValuesForMatchProcessingBehavior(), false),
		},

		"order": {
			Description:  "The order in which the rules will be applied for the Front Door Endpoint. The order value should be sequential and begin at `1` (e.g. `1`, `2`, `3`...). A Front Door Rule with a lesser order value will be applied before a rule with a greater order value.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},

		"actions": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"url_redirect": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"redirect_type": {
									Description:  "The response type to return to the requestor.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(rules.PossibleValuesForRedirectType(), false),
								},

								"redirect_protocol": {
									Description:  "The protocol the request is redirected as.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      string(rules.DestinationProtocolMatchRequest),
									ValidateFunc: validation.StringInSlice(rules.PossibleValuesForDestinationProtocol(), false),
								},

								// Omit to preserve the incoming path. Issue #18249
								"destination_path": {
									Description:  "The path to use in the redirect. Leave this unset to preserve the incoming path.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringStartsWithOneOf("/"),
								},

								// Omit to preserve the incoming host. Issue #18249
								"destination_host_name": {
									Description:  "The host name you want the request to be redirected to. Leave this unset to preserve the incoming host.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringLenBetween(1, 2048),
								},

								// Omit to preserve the incoming query string. Issue #18249 & #19682
								"query_string": {
									Description: "The query string used in the redirect URL. Leave this unset to preserve the incoming query string. The maximum allowed length for this field is `2048` characters.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									// Update validation logic to match RP. Issue #19097
									ValidateFunc: helpers.ValidateCdnFrontDoorUrlRedirectActionQueryString,
								},

								// NOTE: it is valid for the destination fragment to be an empty string.
								// Leave blank to preserve the incoming fragment. Issue #18249
								"destination_fragment": {
									Description: "The fragment to use in the redirect. Leave this unset to preserve the incoming fragment.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									ValidateFunc: validation.All(
										validation.StringLenBetween(1, 1024),
										validation.StringDoesNotStartWithOneOf("#"),
									),
								},
							},
						},
					},

					"url_rewrite": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"source_pattern": {
									Description:  "The source pattern in the URL path to replace.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringStartsWithOneOf("/"),
								},

								"destination_path": {
									Description:  "The destination path to use in the rewrite.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringStartsWithOneOf("/"),
								},

								"preserve_unmatched_path_enabled": {
									Description: "Whether to append the remaining path after the source pattern to the new destination path.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},
							},
						},
					},

					"edge_action": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"cdn_frontdoor_edge_action_id": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: edgeactions.ValidateEdgeActionID,
								},

								// `ClientResponse` and `OriginRequest` are also defined in the API specification, but the service
								// currently rejects them
								"invocation_point": {
									Type:     pluginsdk.TypeString,
									Required: true,
									ValidateFunc: validation.StringInSlice([]string{
										string(rules.InvocationPointClientRequest),
									}, false),
								},
							},
						},
					},

					"modify_request_header": cdnFrontDoorRuleActionModifyHeaderSchema(),

					"modify_response_header": cdnFrontDoorRuleActionModifyHeaderSchema(),

					"route_configuration_override": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"origin_group": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"cdn_frontdoor_origin_group_id": {
												Description:  "The Front Door Origin Group resource ID that the request should be routed to.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: afdorigingroups.ValidateOriginGroupID,
											},
											"forwarding_protocol": {
												Description:  "The forwarding protocol the request is redirected as.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validation.StringInSlice(rules.PossibleValuesForForwardingProtocol(), false),
											},
										},
									},
								},

								"caching": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"behaviour": {
												Description:  "Controls how Front Door handles cache behaviour for the response.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validation.StringInSlice(helpers.PossibleValuesForRuleCacheBehavior(), false),
											},
											"duration": {
												Description:  "When `behaviour` is set to `OverrideAlways` or `OverrideIfOriginMissing`, this field specifies the cache duration to use and is required. The maximum. If the desired maximum cache duration is less than `1` day, specify it in the `HH:MM:SS` format, for example `23:59:59`.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: helpers.ValidateCdnFrontDoorCacheDuration,
											},
											"compression_enabled": {
												Description: "Whether compression is enabled.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     false,
											},
											"query_string_behaviour": {
												Description:  "Controls how query strings contribute to the cache key.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(rules.PossibleValuesForRuleQueryStringCachingBehavior(), false),
											},
											"query_string_parameters": {
												Description: "A list of query string parameter names. A maximum of `100` parameters may be defined.",
												Type:        pluginsdk.TypeList,
												Optional:    true,
												MaxItems:    100,
												Elem: &pluginsdk.Schema{
													Type: pluginsdk.TypeString,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},

		"conditions": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"remote_address": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "The type of remote address to match.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues([]string{string(rules.RemoteAddressOperatorGeoMatch), string(rules.RemoteAddressOperatorIPMatch)}), false),
								},
								"values": helpers.CdnFrontDoorRuleValuesRequiredSchema(),
							},
						},
					},

					"request_method": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForRequestMethodOperator()), false),
								},
								"values": {
									Description: "A list of one or more HTTP methods. If multiple values are specified, they are evaluated using `OR` logic.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									MinItems:    1,
									MaxItems:    7,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice(rules.PossibleValuesForRequestMethodMatchValue(), false),
									},
								},
							},
						},
					},

					"query_string": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForQueryStringOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"post_argument": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": helpers.CdnFrontDoorRuleConditionNameSchema("A string value representing the name of the `POST` argument."),
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForPostArgsOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_url": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForRequestUriOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_header": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": helpers.CdnFrontDoorRuleConditionNameSchema("The name of the request header."),
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForRequestHeaderOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_body": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForRequestBodyOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_scheme": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForRequestSchemeMatchConditionParametersOperator()), false),
								},
								"values": {
									Description: "The request protocol to match.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									MinItems:    1,
									// This uses a List instead of a String to stay consistent with the other conditions, even though only 1 item can be defined
									MaxItems: 1,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice(rules.PossibleValuesForRequestSchemeMatchValue(), false),
									},
								},
							},
						},
					},

					"request_path": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForURLPathOperator()), false),
								},
								"values": {
									Description: "One or more values representing the request path to match. Do not include the leading slash (`/`). If multiple values are specified, they are evaluated using `OR` logic.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									MaxItems:    25,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_file_extension": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForURLFileExtensionOperator()), false),
								},
								"values": {
									Description: "One or more values representing the request file extension to match. If multiple values are specified, they are evaluated using `OR` logic.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									MaxItems:    25,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"request_filename": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForURLFileNameOperator()), false),
								},
								// making optional for issue #23504
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"http_version": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForHTTPVersionOperator()), false),
								},
								"values": helpers.CdnFrontDoorRuleHttpVersionValuesSchema(),
							},
						},
					},

					"request_cookies": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": helpers.CdnFrontDoorRuleConditionNameSchema("The name of the cookie."),
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForCookiesOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"device_type": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForIsDeviceOperator()), false),
								},
								"values": {
									Description: "The device type to match.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									MinItems:    1,
									// This uses a List instead of a String to stay consistent with the other conditions, even though only 1 item can be defined
									MaxItems: 1,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice(rules.PossibleValuesForIsDeviceMatchValue(), false),
									},
								},
							},
						},
					},

					"socket_address": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "The type of match.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues([]string{string(rules.SocketAddrOperatorIPMatch)}), false),
								},
								"values": helpers.CdnFrontDoorSocketAddressValuesSchema(),
							},
						},
					},

					"client_port": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForClientPortOperator()), false),
								},
								"values": helpers.CdnFrontDoorRuleValuesOptionalSchema(),
							},
						},
					},

					"server_port": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForQueryStringOperator()), false),
								},
								"values": helpers.CdnFrontDoorServerPortValuesSchema(),
							},
						},
					},

					"host_name": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Description:  "A condition operator.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForHostNameOperator()), false),
								},
								"values":     helpers.CdnFrontDoorRuleValuesOptionalSchema(),
								"transforms": cdnFrontDoorRuleTransformsSchema(),
							},
						},
					},

					"ssl_protocol": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"operator": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(helpers.CdnFrontDoorRuleConditionOperatorPossibleValues(rules.PossibleValuesForSslProtocolOperator()), false),
								},
								"values": {
									Type:     pluginsdk.TypeSet,
									Required: true,
									MinItems: 1,
									MaxItems: 3,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice(rules.PossibleValuesForSslProtocol(), false),
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (c Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"cdn_frontdoor_rule_set_name": {
			Description: "The name of the Front Door Rule Set containing this Front Door Rule.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (c Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			rd := metadata.ResourceDiff

			// `ConflictsWith` isn't evaluated while any value within `actions` is unknown, which is the case for the ID of
			// an Edge Action created in the same configuration, so this is checked here instead
			if len(rd.Get("actions.0.edge_action").([]interface{})) == 0 {
				return nil
			}

			for _, action := range []string{
				"modify_request_header",
				"modify_response_header",
				"route_configuration_override",
				"url_redirect",
				"url_rewrite",
			} {
				if len(rd.Get("actions.0."+action).([]interface{})) > 0 {
					return errEdgeActionWithOtherAction
				}
			}

			return nil
		},
	}
}
