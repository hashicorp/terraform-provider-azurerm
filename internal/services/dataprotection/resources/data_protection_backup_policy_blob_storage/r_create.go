// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_policy_blob_storage

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/basebackuppolicyresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const (
	blobStorageOperationalDefaultRetentionRuleName = "Default_OperationalStore"
	blobStorageVaultDefaultRetentionRuleName       = "Default"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := dataprotectionclient.From(metadata.Client).BackupPolicyClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var model BackupPolicyBlobStorageModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			vaultId, err := basebackuppolicyresources.ParseBackupVaultID(model.VaultId)
			if err != nil {
				return err
			}
			id := basebackuppolicyresources.NewBackupPolicyID(subscriptionId, vaultId.ResourceGroupName, vaultId.BackupVaultName, model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.BackupPoliciesGet(ctx, id)
				if err != nil {
					if !response.WasNotFound(existing.HttpResponse) {
						return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
					}
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			policyRules := make([]basebackuppolicyresources.BasePolicyRule, 0)

			// expand the default operational retention rule when the operational default duration is specified
			if model.OperationalDefaultRetentionDuration != "" {
				policyRules = append(policyRules, expandBackupPolicyBlobStorageDefaultRetentionRule(model.OperationalDefaultRetentionDuration, basebackuppolicyresources.DataStoreTypesOperationalStore))
			}

			// expand the default vault retention rule when the vault default duration is specified
			if model.VaultDefaultRetentionDuration != "" {
				taggingCriteria, err := expandBackupPolicyBlobStorageTaggingCriteria(model.RetentionRules)
				if err != nil {
					return err
				}
				policyRules = append(policyRules, expandBackupPolicyBlobStorageAzureBackupRules(model.BackupRepeatingTimeIntervals, model.TimeZone, taggingCriteria)...)
				policyRules = append(policyRules, expandBackupPolicyBlobStorageDefaultRetentionRule(model.VaultDefaultRetentionDuration, basebackuppolicyresources.DataStoreTypesVaultStore))
			}

			// expand the vault retention rules when specified, the operational backup cannot specify retention rules.
			if len(model.RetentionRules) > 0 {
				policyRules = append(policyRules, expandBackupPolicyBlobStorageAzureRetentionRules(model.RetentionRules)...)
			}

			parameters := basebackuppolicyresources.BaseBackupPolicyResource{
				Properties: &basebackuppolicyresources.BackupPolicy{
					PolicyRules:     policyRules,
					DatasourceTypes: []string{"Microsoft.Storage/storageAccounts/blobServices"},
				},
			}

			if _, err := client.BackupPoliciesCreateOrUpdate(ctx, id, parameters); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}

func expandBackupPolicyBlobStorageTaggingCriteria(input []RetentionRule) ([]basebackuppolicyresources.TaggingCriteria, error) {
	results := []basebackuppolicyresources.TaggingCriteria{
		{
			IsDefault:       true,
			TaggingPriority: 99,
			TagInfo: basebackuppolicyresources.RetentionTag{
				Id:      pointer.To("Default_"),
				TagName: blobStorageVaultDefaultRetentionRuleName,
			},
		},
	}

	for _, item := range input {
		if len(item.Criteria) == 0 {
			return nil, fmt.Errorf("`criteria` is required for `retention_rule` %q", item.Name)
		}

		results = append(results, basebackuppolicyresources.TaggingCriteria{
			Criteria:        expandBackupPolicyBlobStorageCriteria(item.Criteria),
			TaggingPriority: item.Priority,
			TagInfo: basebackuppolicyresources.RetentionTag{
				Id:      pointer.To(item.Name + "_"),
				TagName: item.Name,
			},
		})
	}

	return results, nil
}

func expandBackupPolicyBlobStorageCriteria(input []Criteria) *[]basebackuppolicyresources.BackupCriteria {
	results := make([]basebackuppolicyresources.BackupCriteria, 0)

	for _, item := range input {
		var absoluteCriteria []basebackuppolicyresources.AbsoluteMarker
		if item.AbsoluteCriteria != "" {
			absoluteCriteria = []basebackuppolicyresources.AbsoluteMarker{basebackuppolicyresources.AbsoluteMarker(item.AbsoluteCriteria)}
		}

		var daysOfMonth []basebackuppolicyresources.Day
		if len(item.DaysOfMonth) > 0 {
			daysOfMonth = make([]basebackuppolicyresources.Day, 0)
			for _, value := range item.DaysOfMonth {
				daysOfMonth = append(daysOfMonth, basebackuppolicyresources.Day{
					Date:   pointer.To(value),
					IsLast: pointer.To(value == 0),
				})
			}
		}

		var daysOfWeek []basebackuppolicyresources.DayOfWeek
		if len(item.DaysOfWeek) > 0 {
			daysOfWeek = make([]basebackuppolicyresources.DayOfWeek, 0)
			for _, value := range item.DaysOfWeek {
				daysOfWeek = append(daysOfWeek, basebackuppolicyresources.DayOfWeek(value))
			}
		}

		var monthsOfYear []basebackuppolicyresources.Month
		if len(item.MonthsOfYear) > 0 {
			monthsOfYear = make([]basebackuppolicyresources.Month, 0)
			for _, value := range item.MonthsOfYear {
				monthsOfYear = append(monthsOfYear, basebackuppolicyresources.Month(value))
			}
		}

		var scheduleTimes *[]string
		if len(item.ScheduledBackupTimes) > 0 {
			scheduleTimes = pointer.To(item.ScheduledBackupTimes)
		}

		var weeksOfMonth []basebackuppolicyresources.WeekNumber
		if len(item.WeeksOfMonth) > 0 {
			weeksOfMonth = make([]basebackuppolicyresources.WeekNumber, 0)
			for _, value := range item.WeeksOfMonth {
				weeksOfMonth = append(weeksOfMonth, basebackuppolicyresources.WeekNumber(value))
			}
		}

		results = append(results, basebackuppolicyresources.ScheduleBasedBackupCriteria{
			AbsoluteCriteria: &absoluteCriteria,
			DaysOfMonth:      &daysOfMonth,
			DaysOfTheWeek:    &daysOfWeek,
			MonthsOfYear:     &monthsOfYear,
			ScheduleTimes:    scheduleTimes,
			WeeksOfTheMonth:  &weeksOfMonth,
		})
	}

	return &results
}

func expandBackupPolicyBlobStorageAzureBackupRules(intervals []string, timeZone string, taggingCriteria []basebackuppolicyresources.TaggingCriteria) []basebackuppolicyresources.BasePolicyRule {
	return []basebackuppolicyresources.BasePolicyRule{
		basebackuppolicyresources.AzureBackupRule{
			Name: "BackupIntervals",
			DataStore: basebackuppolicyresources.DataStoreInfoBase{
				DataStoreType: basebackuppolicyresources.DataStoreTypesVaultStore,
				ObjectType:    "DataStoreInfoBase",
			},
			BackupParameters: &basebackuppolicyresources.AzureBackupParams{
				BackupType: "Discrete",
			},
			Trigger: basebackuppolicyresources.ScheduleBasedTriggerContext{
				Schedule: basebackuppolicyresources.BackupSchedule{
					RepeatingTimeIntervals: intervals,
					TimeZone:               pointer.To(timeZone),
				},
				TaggingCriteria: taggingCriteria,
			},
		},
	}
}

func expandBackupPolicyBlobStorageDefaultRetentionRule(duration string, dataStoreType basebackuppolicyresources.DataStoreTypes) basebackuppolicyresources.BasePolicyRule {
	name := blobStorageVaultDefaultRetentionRuleName
	if dataStoreType == basebackuppolicyresources.DataStoreTypesOperationalStore {
		name = blobStorageOperationalDefaultRetentionRuleName
	}

	return basebackuppolicyresources.AzureRetentionRule{
		Name:      name,
		IsDefault: pointer.To(true),
		Lifecycles: []basebackuppolicyresources.SourceLifeCycle{
			{
				DeleteAfter: basebackuppolicyresources.AbsoluteDeleteOption{
					Duration: duration,
				},
				SourceDataStore: basebackuppolicyresources.DataStoreInfoBase{
					DataStoreType: dataStoreType,
					ObjectType:    "DataStoreInfoBase",
				},
				TargetDataStoreCopySettings: &[]basebackuppolicyresources.TargetCopySetting{},
			},
		},
	}
}

func expandBackupPolicyBlobStorageAzureRetentionRules(input []RetentionRule) []basebackuppolicyresources.BasePolicyRule {
	results := make([]basebackuppolicyresources.BasePolicyRule, 0)

	for _, item := range input {
		results = append(results, basebackuppolicyresources.AzureRetentionRule{
			Name:       item.Name,
			IsDefault:  pointer.To(false),
			Lifecycles: expandBackupPolicyBlobStorageLifeCycles(item.LifeCycle),
		})
	}

	return results
}

func expandBackupPolicyBlobStorageLifeCycles(input []LifeCycle) []basebackuppolicyresources.SourceLifeCycle {
	results := make([]basebackuppolicyresources.SourceLifeCycle, 0)

	for _, item := range input {
		results = append(results, basebackuppolicyresources.SourceLifeCycle{
			DeleteAfter: basebackuppolicyresources.AbsoluteDeleteOption{
				Duration: item.Duration,
			},
			SourceDataStore: basebackuppolicyresources.DataStoreInfoBase{
				DataStoreType: basebackuppolicyresources.DataStoreTypes(item.DataStoreType),
				ObjectType:    "DataStoreInfoBase",
			},
			TargetDataStoreCopySettings: &[]basebackuppolicyresources.TargetCopySetting{},
		})
	}

	return results
}
