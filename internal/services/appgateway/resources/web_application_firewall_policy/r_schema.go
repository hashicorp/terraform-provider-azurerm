// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package web_application_firewall_policy

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/webapplicationfirewallpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appgateway/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func webApplicationFirewallPolicySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the policy.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"location": commonschema.Location(),

		"resource_group_name": azure.SchemaResourceGroupNameDiffSuppress(),

		"custom_rules": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"action": {
						Description: "Type of action.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(webapplicationfirewallpolicies.WebApplicationFirewallActionAllow),
							string(webapplicationfirewallpolicies.WebApplicationFirewallActionBlock),
							string(webapplicationfirewallpolicies.WebApplicationFirewallActionLog),
							string(webapplicationfirewallpolicies.ActionTypeJSChallenge),
						}, false),
					},
					"enabled": {
						Description: "Describes if the policy is in enabled state or disabled state.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},
					"match_conditions": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"match_values": {
									Description: "A list of match values. This is **Required** when the `operator` is not `Any`.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
								"match_variables": {
									Type:     pluginsdk.TypeList,
									Required: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"variable_name": {
												Description:  "The name of the Match Variable.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForWebApplicationFirewallMatchVariable(), false),
											},
											"selector": {
												Description: "Describes field of the matchVariable collection.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},
										},
									},
								},
								"operator": {
									Description:  "Describes operator to be matched.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForWebApplicationFirewallOperator(), false),
								},
								"negation_condition": {
									Description: "Describes if this is negate condition.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
								},
								"transforms": {
									Description: "A list of transformations to do before the match is attempted.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForWebApplicationFirewallTransform(), false),
									},
								},
							},
						},
					},
					"priority": {
						Description: "Describes priority of the rule. Rules with a lower value will be evaluated before rules with a higher value.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},
					"rule_type": {
						Description:  "Describes the type of rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForWebApplicationFirewallRuleType(), false),
					},
					"name": {
						Description: "The name of the resource that is unique within a policy. This name can be used to access the resource.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},
					"rate_limit_duration": {
						Description:  "The duration at which the rate limit policy will be applied.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForApplicationGatewayFirewallRateLimitDuration(), false),
					},
					"rate_limit_threshold": {
						Description:  "The threshold value for the rate limit policy.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntAtLeast(1),
					},
					"group_rate_limit_by": {
						Description: "What grouping the rate limit will count requests by.",
						// group variables combination not supported yet, use a single variable name
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForApplicationGatewayFirewallUserSessionVariable(), false),
					},
				},
			},
		},

		"managed_rules": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"exception": {
						Description: "A maximum of 60 exceptions is supported per policy.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						MinItems:    1,
						MaxItems:    60, // https://learn.microsoft.com/azure/web-application-firewall/ag/application-gateway-exceptions#limitations
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"exception_rule_set": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"type": {
												Description:  "The rule set type.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.ValidateWebApplicationFirewallPolicyExclusionRuleSetType,
											},
											"version": {
												Description:  "The rule set version.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.ValidateWebApplicationFirewallPolicyExclusionRuleSetVersion,
											},
											"rule_group": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"rule_group_name": {
															Type:         pluginsdk.TypeString,
															Required:     true,
															ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleGroupName,
														},
														"rules": {
															Type:     pluginsdk.TypeList,
															Optional: true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},
													},
												},
											},
										},
									},
								},
								"match_variable": {
									Description:  "The request attribute to match.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForExceptionEntryMatchVariable(), false),
								},
								"value_match_operator": {
									Description:  "The operator used to match `values`.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForExceptionEntryValueMatchOperator(), false),
								},
								"values": {
									Description: "A non-empty list of values to match.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									MinItems:    1,
									MaxItems:    600, // https://learn.microsoft.com/azure/web-application-firewall/ag/application-gateway-exceptions#limitations
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringLenBetween(1, 256),
									},
								},
								"selector": {
									Description:  "The request header selector to match.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"selector_match_operator": {
									Description:  "The operator used to match `selector`.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForExceptionEntrySelectorMatchOperator(), false),
								},
							},
						},
					},
					"exclusion": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"match_variable": {
									Description:  "The name of the Match Variable.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForOwaspCrsExclusionEntryMatchVariable(), false),
								},
								"selector": {
									Description:  "Describes field of the matchVariable collection.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.NoZeroValues,
								},
								"selector_match_operator": {
									Description:  "Describes operator to be matched.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForOwaspCrsExclusionEntrySelectorMatchOperator(), false),
								},
								"excluded_rule_set": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"type": {
												Description:  "The rule set type.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												Default:      "OWASP",
												ValidateFunc: validate.ValidateWebApplicationFirewallPolicyExclusionRuleSetType,
											},
											"version": {
												Description:  "The rule set version.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												Default:      "3.2",
												ValidateFunc: validate.ValidateWebApplicationFirewallPolicyExclusionRuleSetVersion,
											},
											"rule_group": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"rule_group_name": {
															Type:         pluginsdk.TypeString,
															Required:     true,
															ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleGroupName,
														},
														"excluded_rules": {
															Type:     pluginsdk.TypeList,
															Optional: true,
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
					"managed_rule_set": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"type": {
									Description:  "The rule set type.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      "OWASP",
									ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleSetType,
								},
								"version": {
									Description:  "The rule set version.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleSetVersion,
								},
								"rule_group_override": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"rule_group_name": {
												Description:  "The name of the Rule Group.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleGroupName,
											},
											"rule": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"id": {
															Description:  "Identifier for the managed rule.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"enabled": {
															Description: "Describes if the managed rule is in enabled state or disabled state.",
															Type:        pluginsdk.TypeBool,
															Optional:    true,
															Default:     false,
														},

														"action": {
															Description:  "Describes the override action to be applied when rule matches. `JSChallenge` is only valid for rulesets of type `Microsoft_BotManagerRuleSet`.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForActionType(), false),
														},

														// Although "None" is in the api list, it will be omitted.
														"sensitivity_level": {
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForSensitivityType(), false),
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
			},
		},

		"policy_settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"enabled": {
						Description: "Describes if the policy is in enabled state or disabled state.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"mode": {
						Description:  "Describes if it is in detection mode or prevention mode at the policy level.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(webapplicationfirewallpolicies.WebApplicationFirewallModePrevention),
						ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForWebApplicationFirewallMode(), false),
					},

					"request_body_check": {
						Description: "Whether Request Body Inspection is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"file_upload_limit_in_mb": {
						Description:  "The File Upload Limit in MB.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      100,
						ValidateFunc: validation.IntBetween(1, 4000),
					},

					"request_body_enforcement": {
						Description: "Whether the firewall should block a request with body size greater than `max_request_body_size_in_kb`.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"file_upload_enforcement": {
						Description: "Whether the firewall should block a request with upload size greater than `file_upload_limit_in_mb`.",
						Type:        pluginsdk.TypeBool,
						/*
							NOTE: O+C: This value defaults to true but is only available under certain conditions (i.e. when version is 3.2)
								managed_rules {
									managed_rule_set {
									 type  = "OWASP"
									 version = "3.2"
									}
								 }
						*/
						Optional: true,
					},

					"max_request_body_size_in_kb": {
						Description:  "The Maximum Request Body Size in KB.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      128,
						ValidateFunc: validation.IntBetween(8, 2000),
					},

					"request_body_inspect_limit_in_kb": {
						Description:  "The maximum request body inspection limit in KB for the Web Application Firewall.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      128,
						ValidateFunc: validation.IntAtLeast(0),
					},

					"js_challenge_cookie_expiration_in_minutes": {
						Description:  "The JavaScript challenge cookie validity lifetime in minutes. The user is challenged after the lifetime expires.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      30,
						ValidateFunc: validation.IntBetween(5, 1440),
					},

					"log_scrubbing": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"enabled": {
									Description: "Whether the log scrubbing is enabled or disabled.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     true,
								},

								"rule": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"enabled": {
												Description: "Describes if the managed rule is in enabled state or disabled state.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     true,
											},

											"match_variable": {
												Type:     pluginsdk.TypeString,
												Required: true,
												ValidateFunc: validation.StringInSlice(
													webapplicationfirewallpolicies.PossibleValuesForScrubbingRuleEntryMatchVariable(),
													false,
												),
											},

											"selector_match_operator": {
												Type:     pluginsdk.TypeString,
												Optional: true,
												Default:  "Equals",
												ValidateFunc: validation.StringInSlice(
													webapplicationfirewallpolicies.PossibleValuesForScrubbingRuleEntryMatchOperator(),
													false,
												),
											},

											"selector": {
												Description: "When matchVariable is a collection, operator used to specify which elements in the collection this rule applies to.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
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

		"http_listener_ids": {
			Description: "A list of HTTP Listener IDs from an `azurerm_application_gateway`.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
		},

		"path_based_rule_ids": {
			Description: "A list of URL Path Map Path Rule IDs from an `azurerm_application_gateway`.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
		},

		"tags": commonschema.Tags(),
	}
}
