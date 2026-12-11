// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_database

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/longtermretentionpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2026-08-01-preview/backupshorttermretentionpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func LongTermRetentionPolicySchema() *pluginsdk.Schema {
	atLeastOneOf := []string{
		"long_term_retention_policy.0.weekly_retention", "long_term_retention_policy.0.monthly_retention",
		"long_term_retention_policy.0.yearly_retention", "long_term_retention_policy.0.week_of_year",
	}
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				// WeeklyRetention - The weekly retention policy for an LTR backup in an ISO 8601 format.
				"weekly_retention": {
					Description:  "The weekly retention policy for an LTR backup in an ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "PT0S",
					ValidateFunc: validation.ISO8601Duration,
					AtLeastOneOf: atLeastOneOf,
				},

				// MonthlyRetention - The monthly retention policy for an LTR backup in an ISO 8601 format.
				"monthly_retention": {
					Description:  "The monthly retention policy for an LTR backup in an ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "PT0S",
					ValidateFunc: validation.ISO8601Duration,
					AtLeastOneOf: atLeastOneOf,
				},

				// YearlyRetention - The yearly retention policy for an LTR backup in an ISO 8601 format.
				"yearly_retention": {
					Description:  "The yearly retention policy for an LTR backup in an ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "PT0S",
					ValidateFunc: validation.ISO8601Duration,
					AtLeastOneOf: atLeastOneOf,
				},

				// WeekOfYear - The week of year to take the yearly backup in an ISO 8601 format.
				"week_of_year": {
					Description:  "The week of year to take the yearly backup. Value has to be between `1` and `52`.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.IntBetween(0, 52),
					AtLeastOneOf: atLeastOneOf,
				},
			},
		},
	}
}

func ShortTermRetentionPolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"retention_days": {
					Description:  "Point In Time Restore configuration. Value has to be between `1` and `35`.",
					Type:         pluginsdk.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntBetween(1, 35),
				},
				"backup_interval_in_hours": {
					Description:  "The hours between each differential backup. This is only applicable to live databases but not dropped databases. Value has to be `12` or `24`.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.IntInSlice([]int{12, 24}),
				},
				"immutability_locked": {
					Description: "Whether to lock the immutability of backups governed by this short term retention policy.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandLongTermRetentionPolicy(input []any) *longtermretentionpolicies.LongTermRetentionPolicyProperties {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	policy := input[0].(map[string]any)

	output := longtermretentionpolicies.LongTermRetentionPolicyProperties{
		WeeklyRetention:  pointer.To("PT0S"),
		MonthlyRetention: pointer.To("PT0S"),
		YearlyRetention:  pointer.To("PT0S"),
		WeekOfYear:       pointer.To(int64(1)),
	}

	if v, ok := policy["weekly_retention"].(string); ok && v != "" {
		output.WeeklyRetention = pointer.To(v)
	}

	if v, ok := policy["monthly_retention"].(string); ok && v != "" {
		output.MonthlyRetention = pointer.To(v)
	}

	if v, ok := policy["yearly_retention"].(string); ok && v != "" {
		output.YearlyRetention = pointer.To(v)
	}

	if v, ok := policy["week_of_year"].(int); ok && v != 0 {
		output.WeekOfYear = pointer.To(int64(v))
	}
	return pointer.To(output)
}

func FlattenLongTermRetentionPolicy(input *longtermretentionpolicies.LongTermRetentionPolicy) []any {
	if input == nil {
		return []any{}
	}

	monthlyRetention := "PT0S"
	if input.Properties.MonthlyRetention != nil {
		monthlyRetention = pointer.From(input.Properties.MonthlyRetention)
	}

	weeklyRetention := "PT0S"
	if input.Properties.WeeklyRetention != nil {
		weeklyRetention = pointer.From(input.Properties.WeeklyRetention)
	}

	weekOfYear := int64(1)
	if input.Properties.WeekOfYear != nil && pointer.From(input.Properties.WeekOfYear) != 0 {
		weekOfYear = pointer.From(input.Properties.WeekOfYear)
	}

	yearlyRetention := "PT0S"
	if input.Properties.YearlyRetention != nil {
		yearlyRetention = *input.Properties.YearlyRetention
	}

	return []any{
		map[string]any{
			"monthly_retention": monthlyRetention,
			"weekly_retention":  weeklyRetention,
			"week_of_year":      weekOfYear,
			"yearly_retention":  yearlyRetention,
		},
	}
}

func ExpandShortTermRetentionPolicy(input []any) *backupshorttermretentionpolicies.BackupShortTermRetentionPolicyProperties {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	policy := input[0].(map[string]any)

	props := backupshorttermretentionpolicies.BackupShortTermRetentionPolicyProperties{
		RetentionDays: pointer.To(int64(7)),
	}

	if v, ok := policy["retention_days"]; ok {
		props.RetentionDays = pointer.To(int64(v.(int)))
	}

	if v, ok := policy["backup_interval_in_hours"]; ok {
		props.DiffBackupIntervalInHours = pointer.To(backupshorttermretentionpolicies.DiffBackupIntervalInHours(int64(v.(int))))
	}

	if v, ok := policy["immutability_locked"].(bool); ok {
		props.LockImmutability = pointer.To(v)
	}

	return &props
}

func FlattenShortTermRetentionPolicy(input *backupshorttermretentionpolicies.BackupShortTermRetentionPolicy) []any {
	result := make([]any, 0)

	if input == nil || input.Properties == nil {
		return result
	}

	output := map[string]any{}

	output["retention_days"] = int64(7)
	if input.Properties.RetentionDays != nil {
		output["retention_days"] = pointer.From(input.Properties.RetentionDays)
	}

	if input.Properties.DiffBackupIntervalInHours != nil {
		output["backup_interval_in_hours"] = pointer.From(input.Properties.DiffBackupIntervalInHours)
	}

	output["immutability_locked"] = pointer.From(input.Properties.ImmutabilityStatus) == backupshorttermretentionpolicies.ImmutabilityStatusLocked

	result = append(result, output)

	return result
}

func validateShortTermRetentionImmutabilityLock(ctx context.Context, client *backupshorttermretentionpolicies.BackupShortTermRetentionPoliciesClient, id commonids.SqlDatabaseId) error {
	shortTermPolicy, err := client.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("retrieving Short Term Retention Policies for %s: %+v", id, err)
	}

	var immutabilityStatus backupshorttermretentionpolicies.ImmutabilityStatus
	if shortTermPolicy.Model != nil && shortTermPolicy.Model.Properties != nil {
		immutabilityStatus = pointer.From(shortTermPolicy.Model.Properties.ImmutabilityStatus)
	}

	if immutabilityStatus != backupshorttermretentionpolicies.ImmutabilityStatusEnabled {
		return fmt.Errorf("`short_term_retention_policy.0.immutability_locked` cannot be set to `true` when `immutabilityStatus` is `%s` (must be `%s`)", immutabilityStatus, backupshorttermretentionpolicies.ImmutabilityStatusEnabled)
	}

	return nil
}
