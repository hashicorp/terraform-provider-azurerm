// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package backup_policy_vm_workload

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/recoveryservicesbackup/2024-10-01/protectionpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/recoveryservices/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/set"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the VM Workload Backup Policy.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.BackupPolicyName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"recovery_vault_name": {
			Description:  "The name of the Recovery Services Vault to use.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.RecoveryServicesVaultName,
		},

		"protection_policy": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"policy_type": {
						Description: "The type of the VM Workload Backup Policy.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(protectionpolicies.PolicyTypeDifferential),
							string(protectionpolicies.PolicyTypeFull),
							string(protectionpolicies.PolicyTypeIncremental),
							string(protectionpolicies.PolicyTypeLog),
						}, false),
					},

					"backup": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"frequency": {
									Description: "The backup frequency for the VM Workload Backup Policy.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									ValidateFunc: validation.StringInSlice([]string{
										string(protectionpolicies.ScheduleRunTypeDaily),
										string(protectionpolicies.ScheduleRunTypeWeekly),
									}, false),
								},

								"frequency_in_minutes": {
									Description: "The backup frequency in minutes for the VM Workload Backup Policy.",
									Type:        pluginsdk.TypeInt,
									Optional:    true,
									ValidateFunc: validation.IntInSlice([]int{
										15,
										30,
										60,
										120,
										240,
										480,
										720,
										1440,
									}),
								},

								"time": {
									Description: "The time of day to perform the backup in 24hour format.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									ValidateFunc: validation.StringMatch(
										regexp.MustCompile("^([01][0-9]|[2][0-3]):([03][0])$"),
										"Time of day must match the format HH:mm where HH is 00-23 and mm is 00 or 30",
									),
								},

								"weekdays": {
									Description: "The days of the week to perform backups on. This is used when `frequency` is `Weekly`.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type:             pluginsdk.TypeString,
										ValidateFunc:     validation.IsDayOfTheWeek(true),
										DiffSuppressFunc: suppress.CaseDifference,
									},
								},
							},
						},
					},

					"retention_daily": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"count": {
									Description:  "The number of daily backups to keep.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(7, 9999),
								},
							},
						},
					},

					"retention_weekly": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"count": {
									Description:  "The number of weekly backups to keep.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 5163),
								},

								"weekdays": {
									Description: "The weekday backups to retain.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type:             pluginsdk.TypeString,
										ValidateFunc:     validation.IsDayOfTheWeek(true),
										DiffSuppressFunc: suppress.CaseDifference,
									},
								},
							},
						},
					},

					"retention_monthly": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"count": {
									Description:  "The number of monthly backups to keep.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 1188),
								},

								"format_type": {
									Description: "The retention schedule format type for monthly retention policy.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.StringInSlice([]string{
										string(protectionpolicies.RetentionScheduleFormatDaily),
										string(protectionpolicies.RetentionScheduleFormatWeekly),
									}, false),
								},

								"monthdays": {
									Description: "The monthday backups to retain.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeInt,
										ValidateFunc: validation.IntBetween(0, 28),
									},
								},

								"weeks": {
									Description: "The weeks of the month to retain backups of.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											string(protectionpolicies.WeekOfMonthFirst),
											string(protectionpolicies.WeekOfMonthSecond),
											string(protectionpolicies.WeekOfMonthThird),
											string(protectionpolicies.WeekOfMonthFourth),
											string(protectionpolicies.WeekOfMonthLast),
										}, false),
									},
								},

								"weekdays": {
									Description: "The weekday backups to retain.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type:             pluginsdk.TypeString,
										ValidateFunc:     validation.IsDayOfTheWeek(true),
										DiffSuppressFunc: suppress.CaseDifference,
									},
								},
							},
						},
					},

					"retention_yearly": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"count": {
									Description:  "The number of yearly backups to keep.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 99),
								},

								"format_type": {
									Description: "The retention schedule format type for yearly retention policy.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.StringInSlice([]string{
										string(protectionpolicies.RetentionScheduleFormatDaily),
										string(protectionpolicies.RetentionScheduleFormatWeekly),
									}, false),
								},

								"months": {
									Description: "The months of the year to retain backups of.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type:             pluginsdk.TypeString,
										ValidateFunc:     validation.IsMonth(true),
										DiffSuppressFunc: suppress.CaseDifference,
									},
								},

								"monthdays": {
									Description: "The monthday backups to retain.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeInt,
										ValidateFunc: validation.IntBetween(0, 28),
									},
								},

								"weeks": {
									Description: "The weeks of the month to retain backups of.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											string(protectionpolicies.WeekOfMonthFirst),
											string(protectionpolicies.WeekOfMonthSecond),
											string(protectionpolicies.WeekOfMonthThird),
											string(protectionpolicies.WeekOfMonthFourth),
											string(protectionpolicies.WeekOfMonthLast),
										}, false),
									},
								},

								"weekdays": {
									Description: "The weekday backups to retain.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         set.HashStringIgnoreCase,
									Elem: &pluginsdk.Schema{
										Type:             pluginsdk.TypeString,
										ValidateFunc:     validation.IsDayOfTheWeek(true),
										DiffSuppressFunc: suppress.CaseDifference,
									},
								},
							},
						},
					},

					"simple_retention": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"count": {
									Description:  "The count that is used to count retention duration with duration type `Days`.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(7, 35),
								},
							},
						},
					},

					"tiering_policy": {
						Type:     pluginsdk.TypeList,
						MaxItems: 1,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"archived_restore_point": {
									Type:     pluginsdk.TypeList,
									MaxItems: 1,
									Required: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"mode": {
												Type:     pluginsdk.TypeString,
												Required: true,
												ValidateFunc: validation.StringInSlice([]string{
													string(protectionpolicies.TieringModeTierAfter),
													string(protectionpolicies.TieringModeTierRecommended),
												}, false),
											},

											"duration": {
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												ValidateFunc: validation.IntAtLeast(45),
											},

											"duration_type": {
												Type:     pluginsdk.TypeString,
												Optional: true,
												ValidateFunc: validation.StringInSlice([]string{
													string(protectionpolicies.RetentionDurationTypeDays),
													string(protectionpolicies.RetentionDurationTypeWeeks),
													string(protectionpolicies.RetentionDurationTypeMonths),
													string(protectionpolicies.RetentionDurationTypeYears),
												}, false),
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

		"settings": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"time_zone": {
						Description:  "The timezone for the VM Workload Backup Policy.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"compression_enabled": {
						Description: "The compression setting for the VM Workload Backup Policy.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"workload_type": {
			Description: "The VM Workload type for the Backup Policy.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(protectionpolicies.WorkloadTypeSQLDataBase),
				string(protectionpolicies.WorkloadTypeSAPHanaDatabase),
			}, false),
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
