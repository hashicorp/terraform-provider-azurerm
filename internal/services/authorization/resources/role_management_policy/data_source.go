// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package role_management_policy

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/authorization/2020-10-01/rolemanagementpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	authorizationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/authorization/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/billing/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type RoleManagementPolicyDataSourceModel struct {
	Scope                   string                                                  `tfschema:"scope"`
	RoleDefinitionId        string                                                  `tfschema:"role_definition_id"`
	Name                    string                                                  `tfschema:"name"`
	Description             string                                                  `tfschema:"description"`
	ActiveAssignmentRules   []RoleManagementPolicyDataSourceActiveAssignmentRules   `tfschema:"active_assignment_rules"`
	EligibleAssignmentRules []RoleManagementPolicyDataSourceEligibleAssignmentRules `tfschema:"eligible_assignment_rules"`
	ActivationRules         []RoleManagementPolicyDataSourceActivationRules         `tfschema:"activation_rules"`
	NotificationRules       []RoleManagementPolicyDataSourceNotificationEvents      `tfschema:"notification_rules"`
}

type RoleManagementPolicyDataSourceActiveAssignmentRules struct {
	ExpirationRequired     bool   `tfschema:"expiration_required"`
	ExpireAfter            string `tfschema:"expire_after"`
	RequireMultiFactorAuth bool   `tfschema:"require_multifactor_authentication"`
	RequireJustification   bool   `tfschema:"require_justification"`
	RequireTicketInfo      bool   `tfschema:"require_ticket_info"`
}

type RoleManagementPolicyDataSourceEligibleAssignmentRules struct {
	ExpirationRequired bool   `tfschema:"expiration_required"`
	ExpireAfter        string `tfschema:"expire_after"`
}

type RoleManagementPolicyDataSourceActivationRules struct {
	MaximumDuration                 string                                        `tfschema:"maximum_duration"`
	RequireApproval                 bool                                          `tfschema:"require_approval"`
	ApprovalStages                  []RoleManagementPolicyDataSourceApprovalStage `tfschema:"approval_stage"`
	RequireConditionalAccessContext string                                        `tfschema:"required_conditional_access_authentication_context"`
	RequireMultiFactorAuth          bool                                          `tfschema:"require_multifactor_authentication"`
	RequireJustification            bool                                          `tfschema:"require_justification"`
	RequireTicketInfo               bool                                          `tfschema:"require_ticket_info"`
}

type RoleManagementPolicyDataSourceApprovalStage struct {
	PrimaryApprovers []RoleManagementPolicyDataSourceApprover `tfschema:"primary_approver"`
}

type RoleManagementPolicyDataSourceApprover struct {
	ID   string `tfschema:"object_id"`
	Type string `tfschema:"type"`
}

type RoleManagementPolicyDataSourceNotificationEvents struct {
	ActiveAssignments   []RoleManagementPolicyDataSourceNotificationRule `tfschema:"active_assignments"`
	EligibleActivations []RoleManagementPolicyDataSourceNotificationRule `tfschema:"eligible_activations"`
	EligibleAssignments []RoleManagementPolicyDataSourceNotificationRule `tfschema:"eligible_assignments"`
}

type RoleManagementPolicyDataSourceNotificationRule struct {
	AdminNotifications    []RoleManagementPolicyDataSourceNotificationSettings `tfschema:"admin_notifications"`
	ApproverNotifications []RoleManagementPolicyDataSourceNotificationSettings `tfschema:"approver_notifications"`
	AssigneeNotifications []RoleManagementPolicyDataSourceNotificationSettings `tfschema:"assignee_notifications"`
}

type RoleManagementPolicyDataSourceNotificationSettings struct {
	NotificationLevel    string   `tfschema:"notification_level"`
	DefaultRecipients    bool     `tfschema:"default_recipients"`
	AdditionalRecipients []string `tfschema:"additional_recipients"`
}

func (r DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return rolemanagementpolicies.ValidateScopedRoleManagementPolicyID
}

func (r DataSource) ResourceType() string {
	return "azurerm_role_management_policy"
}

func (r DataSource) Description() string {
	return "Use this data source to get information on a role policy for an Azure Management Group, Subscription, Resource Group or resource."
}

func (r DataSource) ModelObject() any {
	return &RoleManagementPolicyDataSourceModel{}
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"role_definition_id": {
			Description:  "The scoped Role Definition ID of the role for which this policy applies.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringMatch(regexp.MustCompile("/providers/Microsoft.Authorization/roleDefinitions/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"), "should be in the format /providers/Microsoft.Authorization/roleDefinitions/00000000-0000-0000-0000-000000000000"),
		},

		"scope": {
			Description: "The scope to which this Role Management Policy applies. Can refer to a Management Group, a subscription, a Resource Group or a resource.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.Any(
				// Elevated access for a global admin is needed to assign roles in this scope:
				// https://learn.microsoft.com/azure/role-based-access-control/elevate-access-global-admin#azure-cli
				// It seems only user account is allowed to be elevated access.
				validation.StringMatch(regexp.MustCompile("/providers/Microsoft.Subscription.*"), "Subscription scope is invalid"),

				validate.EnrollmentID,
				commonids.ValidateManagementGroupID,
				commonids.ValidateSubscriptionID,
				commonids.ValidateResourceGroupID,
				azure.ValidateResourceID,
			),
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the policy.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"description": {
			Description: "The Description of the policy.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"eligible_assignment_rules": {
			Description: "The rules for eligible assignment of the policy.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"expiration_required": {
						Description: "Whether an assignment must have an expiry date.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"expire_after": {
						Description: "The maximum length of time an assignment can be valid, as an ISO8601 duration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"active_assignment_rules": {
			Description: "The rules for active assignment of the policy.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"expiration_required": {
						Description: "Whether an assignment must have an expiry date.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"expire_after": {
						Description: "The maximum length of time an assignment can be valid, as an ISO8601 duration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"require_multifactor_authentication": {
						Description: "Whether multi-factor authentication is required to create new assignments.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"require_justification": {
						Description: "Whether a justification is required to create new assignments.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"require_ticket_info": {
						Description: "Whether ticket information is required to create new assignments.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},
				},
			},
		},

		"activation_rules": {
			Description: "The activation rules of the policy.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"maximum_duration": {
						Description: "The maximum length of time an activated role can be valid, in an ISO8601 Duration format.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"require_approval": {
						Description: "Whether approval is required for activation.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"approval_stage": {
						Description: "The approval stages for the activation.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"primary_approver": {
									Description: "The IDs of the users or groups who can approve the activation.",
									Type:        pluginsdk.TypeSet,
									Computed:    true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"object_id": {
												Description: "The ID of the object which will act as an approver.",
												Type:        pluginsdk.TypeString,
												Computed:    true,
											},

											"type": {
												Description: "The type of object acting as an approver.",
												Type:        pluginsdk.TypeString,
												Computed:    true,
											},
										},
									},
								},
							},
						},
					},

					"required_conditional_access_authentication_context": {
						Description: "The Entra ID Conditional Access context that must be present for activation.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"require_multifactor_authentication": {
						Description: "Whether multi-factor authentication is required to activate the role.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"require_justification": {
						Description: "Whether a justification is required during activation of the role.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},

					"require_ticket_info": {
						Description: "Whether ticket information is required during activation of the role.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},
				},
			},
		},

		"notification_rules": {
			Description: "The notification rules of the policy.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"active_assignments": {
						Description: "Notifications about active assignments.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Resource{
							Schema: notificationRuleDataSourceSchema(),
						},
					},

					"eligible_activations": {
						Description: "Notifications about activations of eligible assignments.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Resource{
							Schema: notificationRuleDataSourceSchema(),
						},
					},

					"eligible_assignments": {
						Description: "Notifications about eligible assignments.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Resource{
							Schema: notificationRuleDataSourceSchema(),
						},
					},
				},
			},
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := authorizationclient.From(metadata.Client).RoleManagementPoliciesClient

			var config RoleManagementPolicyModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding %+v", err)
			}

			id, err := FindRoleManagementPolicyId(ctx, authorizationclient.From(metadata.Client).RoleManagementPoliciesClient, config.Scope, config.RoleDefinitionId)
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("could not find Role Management Policy for Role Definition `%s` and Scope `%s`", config.RoleDefinitionId, config.Scope)
				}

				return fmt.Errorf("retrieving Role Management Policy for Role Definition `%s` and Scope `%s`: %+v", config.RoleDefinitionId, config.Scope, err)
			}

			state := RoleManagementPolicyDataSourceModel{
				Scope:            config.Scope,
				RoleDefinitionId: config.RoleDefinitionId,
			}

			if model := resp.Model; model != nil {
				state.Name = pointer.From(model.Name)

				if prop := model.Properties; prop != nil {
					state.Description = pointer.From(prop.Description)

					// Create the rules structure so we can populate them
					if len(state.EligibleAssignmentRules) == 0 {
						state.EligibleAssignmentRules = make([]RoleManagementPolicyDataSourceEligibleAssignmentRules, 1)
					}
					if len(state.ActiveAssignmentRules) == 0 {
						state.ActiveAssignmentRules = make([]RoleManagementPolicyDataSourceActiveAssignmentRules, 1)
					}
					if len(state.ActivationRules) == 0 {
						state.ActivationRules = make([]RoleManagementPolicyDataSourceActivationRules, 1)
					}
					if len(state.NotificationRules) == 0 {
						state.NotificationRules = make([]RoleManagementPolicyDataSourceNotificationEvents, 1)
					}
					if len(state.NotificationRules[0].EligibleActivations) == 0 {
						state.NotificationRules[0].EligibleActivations = make([]RoleManagementPolicyDataSourceNotificationRule, 1)
					}
					if len(state.NotificationRules[0].ActiveAssignments) == 0 {
						state.NotificationRules[0].ActiveAssignments = make([]RoleManagementPolicyDataSourceNotificationRule, 1)
					}
					if len(state.NotificationRules[0].EligibleAssignments) == 0 {
						state.NotificationRules[0].EligibleAssignments = make([]RoleManagementPolicyDataSourceNotificationRule, 1)
					}

					for _, r := range *prop.Rules {
						switch rule := r.(type) {
						case rolemanagementpolicies.RoleManagementPolicyAuthenticationContextRule:
							if rule.Id != nil && *rule.Id == "AuthenticationContext_EndUser_Assignment" {
								if rule.ClaimValue != nil && *rule.ClaimValue != "" {
									state.ActivationRules[0].RequireConditionalAccessContext = *rule.ClaimValue
								}
							}
						case rolemanagementpolicies.RoleManagementPolicyApprovalRule:
							if rule.Id != nil && *rule.Id == "Approval_EndUser_Assignment" {
								if rule.Setting != nil {
									settings := *rule.Setting
									state.ActivationRules[0].RequireApproval = pointer.From(settings.IsApprovalRequired)
									if settings.ApprovalStages != nil {
										approvalStages := *settings.ApprovalStages
										state.ActivationRules[0].ApprovalStages = make([]RoleManagementPolicyDataSourceApprovalStage, 1)
										approvalStage := approvalStages[0]
										if primaryApprovers := approvalStage.PrimaryApprovers; primaryApprovers != nil && len(*primaryApprovers) > 0 {
											state.ActivationRules[0].ApprovalStages[0].PrimaryApprovers = make([]RoleManagementPolicyDataSourceApprover, len(*primaryApprovers))
											for ia, pa := range *primaryApprovers {
												state.ActivationRules[0].ApprovalStages[0].PrimaryApprovers[ia] = RoleManagementPolicyDataSourceApprover{
													ID:   pointer.From(pa.Id),
													Type: pointer.FromEnum(pa.UserType),
												}
											}
										}
									}
								}
							}
						case rolemanagementpolicies.RoleManagementPolicyEnablementRule:
							if rule.Id != nil && *rule.Id == "Enablement_Admin_Assignment" {
								state.ActiveAssignmentRules[0].RequireMultiFactorAuth = false
								state.ActiveAssignmentRules[0].RequireJustification = false

								if rule.EnabledRules != nil {
									for _, enabledRule := range *rule.EnabledRules {
										switch enabledRule {
										case rolemanagementpolicies.EnablementRulesMultiFactorAuthentication:
											state.ActiveAssignmentRules[0].RequireMultiFactorAuth = true
										case rolemanagementpolicies.EnablementRulesJustification:
											state.ActiveAssignmentRules[0].RequireJustification = true
										}
									}
								}
							}

							if rule.Id != nil && *rule.Id == "Enablement_EndUser_Assignment" {
								state.ActivationRules[0].RequireMultiFactorAuth = false
								state.ActivationRules[0].RequireJustification = false
								state.ActivationRules[0].RequireTicketInfo = false

								if rule.EnabledRules != nil {
									for _, enabledRule := range *rule.EnabledRules {
										switch enabledRule {
										case rolemanagementpolicies.EnablementRulesMultiFactorAuthentication:
											state.ActivationRules[0].RequireMultiFactorAuth = true
										case rolemanagementpolicies.EnablementRulesJustification:
											state.ActivationRules[0].RequireJustification = true
										case rolemanagementpolicies.EnablementRulesTicketing:
											state.ActivationRules[0].RequireTicketInfo = true
										}
									}
								}
							}

						case rolemanagementpolicies.RoleManagementPolicyExpirationRule:
							if rule.Id != nil {
								switch *rule.Id {
								case "Expiration_Admin_Eligibility":
									state.EligibleAssignmentRules[0].ExpirationRequired = pointer.From(rule.IsExpirationRequired)
									state.EligibleAssignmentRules[0].ExpireAfter = pointer.From(rule.MaximumDuration)

								case "Expiration_Admin_Assignment":
									state.ActiveAssignmentRules[0].ExpirationRequired = pointer.From(rule.IsExpirationRequired)
									state.ActiveAssignmentRules[0].ExpireAfter = pointer.From(rule.MaximumDuration)

								case "Expiration_EndUser_Assignment":
									state.ActivationRules[0].MaximumDuration = pointer.From(rule.MaximumDuration)
								}
							}
						case rolemanagementpolicies.RoleManagementPolicyNotificationRule:
							if rule.Id != nil {
								switch *rule.Id {
								case "Notification_Admin_Admin_Assignment":
									state.NotificationRules[0].ActiveAssignments[0].AdminNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Admin_Admin_Eligibility":
									state.NotificationRules[0].EligibleAssignments[0].AdminNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Admin_EndUser_Assignment":
									state.NotificationRules[0].EligibleActivations[0].AdminNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Approver_Admin_Assignment":
									state.NotificationRules[0].ActiveAssignments[0].ApproverNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Approver_Admin_Eligibility":
									state.NotificationRules[0].EligibleAssignments[0].ApproverNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Approver_EndUser_Assignment":
									state.NotificationRules[0].EligibleActivations[0].ApproverNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Requestor_Admin_Assignment":
									state.NotificationRules[0].ActiveAssignments[0].AssigneeNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Requestor_Admin_Eligibility":
									state.NotificationRules[0].EligibleAssignments[0].AssigneeNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}

								case "Notification_Requestor_EndUser_Assignment":
									state.NotificationRules[0].EligibleActivations[0].AssigneeNotifications = []RoleManagementPolicyDataSourceNotificationSettings{
										*flattenNotificationDataSourceSettings(rule),
									}
								}
							}
						}
					}
				}
			}

			metadata.SetID(id)
			return metadata.Encode(&state)
		},
	}
}

func flattenNotificationDataSourceSettings(rule rolemanagementpolicies.RoleManagementPolicyNotificationRule) *RoleManagementPolicyDataSourceNotificationSettings {
	return &RoleManagementPolicyDataSourceNotificationSettings{
		NotificationLevel:    pointer.FromEnum(rule.NotificationLevel),
		DefaultRecipients:    pointer.From(rule.IsDefaultRecipientsEnabled),
		AdditionalRecipients: pointer.From(rule.NotificationRecipients),
	}
}

func notificationRuleDataSourceSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"admin_notifications": {
			Description: "Admin notification settings.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: notificationSettingsDataSourceSchema(),
			},
		},

		"approver_notifications": {
			Description: "Approver notification settings.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: notificationSettingsDataSourceSchema(),
			},
		},

		"assignee_notifications": {
			Description: "Assignee notification settings.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: notificationSettingsDataSourceSchema(),
			},
		},
	}
}

func notificationSettingsDataSourceSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"notification_level": {
			Description: "What level of notifications should be sent.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"default_recipients": {
			Description: "Whether the default recipients receive these notifications.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"additional_recipients": {
			Description: "A list of additional email addresses that will receive these notifications.",
			Type:        pluginsdk.TypeSet,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}
