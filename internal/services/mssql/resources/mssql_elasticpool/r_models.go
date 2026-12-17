// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

type MsSqlElasticPoolModel struct {
	Name                         string                     `tfschema:"name"`
	Location                     string                     `tfschema:"location"`
	ResourceGroupName            string                     `tfschema:"resource_group_name"`
	ServerName                   string                     `tfschema:"server_name"`
	Sku                          []SkuModel                 `tfschema:"sku"`
	MaintenanceConfigurationName string                     `tfschema:"maintenance_configuration_name"`
	PerDatabaseSettings          []PerDatabaseSettingsModel `tfschema:"per_database_settings"`
	MaxSizeBytes                 int64                      `tfschema:"max_size_bytes"`
	MaxSizeGB                    float64                    `tfschema:"max_size_gb"`
	ZoneRedundant                bool                       `tfschema:"zone_redundant"`
	EnclaveType                  string                     `tfschema:"enclave_type"`
	LicenseType                  string                     `tfschema:"license_type"`
	HighAvailabilityReplicaCount int64                      `tfschema:"high_availability_replica_count"`
	Tags                         map[string]string          `tfschema:"tags"`
}

type SkuModel struct {
	Name     string `tfschema:"name"`
	Capacity int64  `tfschema:"capacity"`
	Tier     string `tfschema:"tier"`
	Family   string `tfschema:"family"`
}

type PerDatabaseSettingsModel struct {
	MinCapacity float64 `tfschema:"min_capacity"`
	MaxCapacity float64 `tfschema:"max_capacity"`
}

func (r Resource) ModelObject() any {
	return &MsSqlElasticPoolModel{}
}
