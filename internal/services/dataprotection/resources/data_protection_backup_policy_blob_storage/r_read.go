// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_policy_blob_storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/basebackuppolicyresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := dataprotectionclient.From(metadata.Client).BackupPolicyClient

			id, err := basebackuppolicyresources.ParseBackupPolicyID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.BackupPoliciesGet(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(*id)
				}

				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			vaultId := basebackuppolicyresources.NewBackupVaultID(id.SubscriptionId, id.ResourceGroupName, id.BackupVaultName)
			state := BackupPolicyBlobStorageModel{
				Name:    id.BackupPolicyName,
				VaultId: vaultId.ID(),
			}

			if model := resp.Model; model != nil {
				if properties, ok := model.Properties.(basebackuppolicyresources.BackupPolicy); ok {
					state.BackupRepeatingTimeIntervals, state.TimeZone = flattenBackupPolicyBlobStorageBackupRule(properties.PolicyRules)
					state.OperationalDefaultRetentionDuration = flattenBackupPolicyBlobStorageDefaultRetentionRuleDuration(properties.PolicyRules, basebackuppolicyresources.DataStoreTypesOperationalStore)
					state.VaultDefaultRetentionDuration = flattenBackupPolicyBlobStorageDefaultRetentionRuleDuration(properties.PolicyRules, basebackuppolicyresources.DataStoreTypesVaultStore)
					state.RetentionRules = flattenBackupPolicyBlobStorageRetentionRules(properties.PolicyRules)
				}
			}

			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
				return err
			}

			return metadata.Encode(&state)
		},
	}
}

func flattenBackupPolicyBlobStorageDefaultRetentionRuleDuration(input []basebackuppolicyresources.BasePolicyRule, dsType basebackuppolicyresources.DataStoreTypes) string {
	for _, item := range input {
		if retentionRule, ok := item.(basebackuppolicyresources.AzureRetentionRule); ok && pointer.From(retentionRule.IsDefault) {
			if len(retentionRule.Lifecycles) > 0 {
				if deleteOption, ok := retentionRule.Lifecycles[0].DeleteAfter.(basebackuppolicyresources.AbsoluteDeleteOption); ok {
					if retentionRule.Lifecycles[0].SourceDataStore.DataStoreType == dsType {
						return deleteOption.Duration
					}
				}
			}
		}
	}

	return ""
}

func flattenBackupPolicyBlobStorageBackupRule(input []basebackuppolicyresources.BasePolicyRule) ([]string, string) {
	for _, item := range input {
		if backupRule, ok := item.(basebackuppolicyresources.AzureBackupRule); ok {
			if trigger, ok := backupRule.Trigger.(basebackuppolicyresources.ScheduleBasedTriggerContext); ok {
				return trigger.Schedule.RepeatingTimeIntervals, pointer.From(trigger.Schedule.TimeZone)
			}
		}
	}

	return []string{}, ""
}

func flattenBackupPolicyBlobStorageRetentionRules(input []basebackuppolicyresources.BasePolicyRule) []RetentionRule {
	results := make([]RetentionRule, 0)

	var taggingCriteriaList []basebackuppolicyresources.TaggingCriteria
	for _, item := range input {
		if backupRule, ok := item.(basebackuppolicyresources.AzureBackupRule); ok {
			if trigger, ok := backupRule.Trigger.(basebackuppolicyresources.ScheduleBasedTriggerContext); ok {
				if trigger.TaggingCriteria != nil {
					taggingCriteriaList = trigger.TaggingCriteria
				}
			}
		}
	}

	for _, item := range input {
		retentionRule, ok := item.(basebackuppolicyresources.AzureRetentionRule)
		if !ok || pointer.From(retentionRule.IsDefault) {
			continue
		}

		result := RetentionRule{
			Name:      retentionRule.Name,
			Criteria:  []Criteria{},
			LifeCycle: flattenBackupPolicyBlobStorageLifeCycles(retentionRule.Lifecycles, basebackuppolicyresources.DataStoreTypesVaultStore),
		}

		for _, criteria := range taggingCriteriaList {
			if strings.EqualFold(criteria.TagInfo.TagName, retentionRule.Name) {
				result.Priority = criteria.TaggingPriority
				result.Criteria = flattenBackupPolicyBlobStorageCriteria(criteria.Criteria)
				break
			}
		}

		results = append(results, result)
	}

	return results
}

func flattenBackupPolicyBlobStorageLifeCycles(input []basebackuppolicyresources.SourceLifeCycle, dsType basebackuppolicyresources.DataStoreTypes) []LifeCycle {
	results := make([]LifeCycle, 0)

	for _, item := range input {
		var duration string
		dataStoreType := item.SourceDataStore.DataStoreType
		if deleteOption, ok := item.DeleteAfter.(basebackuppolicyresources.AbsoluteDeleteOption); ok {
			if dataStoreType != dsType {
				continue
			}
			duration = deleteOption.Duration
		}

		results = append(results, LifeCycle{
			Duration:      duration,
			DataStoreType: string(dataStoreType),
		})
	}

	return results
}

func flattenBackupPolicyBlobStorageCriteria(input *[]basebackuppolicyresources.BackupCriteria) []Criteria {
	results := make([]Criteria, 0)

	for _, item := range pointer.From(input) {
		criteria, ok := item.(basebackuppolicyresources.ScheduleBasedBackupCriteria)
		if !ok {
			continue
		}

		result := Criteria{
			DaysOfMonth:          []int64{},
			DaysOfWeek:           []string{},
			MonthsOfYear:         []string{},
			ScheduledBackupTimes: []string{},
			WeeksOfMonth:         []string{},
		}

		if v := pointer.From(criteria.AbsoluteCriteria); len(v) > 0 {
			result.AbsoluteCriteria = string(v[0])
		}

		for _, v := range pointer.From(criteria.DaysOfTheWeek) {
			result.DaysOfWeek = append(result.DaysOfWeek, string(v))
		}

		for _, v := range pointer.From(criteria.DaysOfMonth) {
			result.DaysOfMonth = append(result.DaysOfMonth, pointer.From(v.Date))
		}

		for _, v := range pointer.From(criteria.MonthsOfYear) {
			result.MonthsOfYear = append(result.MonthsOfYear, string(v))
		}

		for _, v := range pointer.From(criteria.WeeksOfTheMonth) {
			result.WeeksOfMonth = append(result.WeeksOfMonth, string(v))
		}

		result.ScheduledBackupTimes = append(result.ScheduledBackupTimes, pointer.From(criteria.ScheduleTimes)...)

		results = append(results, result)
	}

	return results
}
