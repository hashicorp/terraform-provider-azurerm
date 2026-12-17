// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/publicmaintenanceconfigurations"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/elasticpools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *commonids.SqlElasticPoolId, model *elasticpools.ElasticPool) error {
	state := MsSqlElasticPoolModel{
		Name:              id.ElasticPoolName,
		ResourceGroupName: id.ResourceGroupName,
		ServerName:        id.ServerName,
	}

	if model != nil {
		state.Location = location.Normalize(model.Location)
		state.Sku = flattenSku(model.Sku)
		state.Tags = pointer.From(model.Tags)

		if props := model.Properties; props != nil {
			state.EnclaveType = pointer.FromEnum(props.PreferredEnclaveType)
			state.MaxSizeBytes = pointer.From(props.MaxSizeBytes)
			state.MaxSizeGB = float64(state.MaxSizeBytes) / 1073741824

			state.ZoneRedundant = pointer.From(props.ZoneRedundant)

			licenseType := string(elasticpools.ElasticPoolLicenseTypeLicenseIncluded)
			if props.LicenseType != nil {
				licenseType = string(*props.LicenseType)
			}
			state.LicenseType = licenseType
			state.HighAvailabilityReplicaCount = pointer.From(props.HighAvailabilityReplicaCount)
			state.PerDatabaseSettings = flattenPerDatabaseSettings(props.PerDatabaseSettings)

			if v := pointer.From(props.MaintenanceConfigurationId); v != "" {
				maintenanceConfigId, err := publicmaintenanceconfigurations.ParsePublicMaintenanceConfigurationIDInsensitively(v)
				if err != nil {
					return err
				}
				state.MaintenanceConfigurationName = maintenanceConfigId.PublicMaintenanceConfigurationName
			}
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenSku(input *elasticpools.Sku) []SkuModel {
	if input == nil {
		return []SkuModel{}
	}

	return []SkuModel{
		{
			Name:     input.Name,
			Tier:     pointer.From(input.Tier),
			Family:   pointer.From(input.Family),
			Capacity: pointer.From(input.Capacity),
		},
	}
}

func flattenPerDatabaseSettings(input *elasticpools.ElasticPoolPerDatabaseSettings) []PerDatabaseSettingsModel {
	if input == nil {
		return []PerDatabaseSettingsModel{}
	}

	return []PerDatabaseSettingsModel{
		{
			MinCapacity: pointer.From(input.MinCapacity),
			MaxCapacity: pointer.From(input.MaxCapacity),
		},
	}
}
