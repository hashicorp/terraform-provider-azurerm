// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_policy_blob_storage

type BackupPolicyBlobStorageModel struct {
	Name                                string          `tfschema:"name"`
	VaultId                             string          `tfschema:"vault_id"`
	BackupRepeatingTimeIntervals        []string        `tfschema:"backup_repeating_time_intervals"`
	OperationalDefaultRetentionDuration string          `tfschema:"operational_default_retention_duration"`
	TimeZone                            string          `tfschema:"time_zone"`
	VaultDefaultRetentionDuration       string          `tfschema:"vault_default_retention_duration"`
	RetentionRules                      []RetentionRule `tfschema:"retention_rule"`
}

type RetentionRule struct {
	Name      string      `tfschema:"name"`
	Criteria  []Criteria  `tfschema:"criteria"`
	LifeCycle []LifeCycle `tfschema:"life_cycle"`
	Priority  int64       `tfschema:"priority"`
}

type Criteria struct {
	AbsoluteCriteria     string   `tfschema:"absolute_criteria"`
	DaysOfMonth          []int64  `tfschema:"days_of_month"`
	DaysOfWeek           []string `tfschema:"days_of_week"`
	MonthsOfYear         []string `tfschema:"months_of_year"`
	ScheduledBackupTimes []string `tfschema:"scheduled_backup_times"`
	WeeksOfMonth         []string `tfschema:"weeks_of_month"`
}

type LifeCycle struct {
	DataStoreType string `tfschema:"data_store_type"`
	Duration      string `tfschema:"duration"`
}

func (r Resource) ModelObject() any {
	return &BackupPolicyBlobStorageModel{}
}
