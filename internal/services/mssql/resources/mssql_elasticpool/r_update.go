// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/publicmaintenanceconfigurations"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/elasticpools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).ElasticPoolsClient

			id, err := commonids.ParseSqlElasticPoolID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config MsSqlElasticPoolModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}

			model := *existing.Model
			if model.Properties == nil {
				model.Properties = &elasticpools.ElasticPoolProperties{}
			}

			props := model.Properties

			if metadata.ResourceData.HasChange("sku") {
				model.Sku = expandSku(config.Sku)
			}

			if metadata.ResourceData.HasChange("tags") {
				tags := config.Tags
				if tags == nil {
					tags = map[string]string{}
				}
				model.Tags = pointer.To(tags)
			}

			if metadata.ResourceData.HasChange("maintenance_configuration_name") {
				maintenanceConfigId := publicmaintenanceconfigurations.NewPublicMaintenanceConfigurationID(id.SubscriptionId, config.MaintenanceConfigurationName)
				props.MaintenanceConfigurationId = pointer.To(maintenanceConfigId.ID())
			}

			if metadata.ResourceData.HasChange("license_type") {
				props.LicenseType = pointer.ToEnum[elasticpools.ElasticPoolLicenseType](config.LicenseType)
			}

			if metadata.ResourceData.HasChange("zone_redundant") {
				props.ZoneRedundant = pointer.To(config.ZoneRedundant)
			}

			if metadata.ResourceData.HasChange("enclave_type") {
				if config.EnclaveType != "" {
					props.PreferredEnclaveType = pointer.ToEnum[elasticpools.AlwaysEncryptedEnclaveType](config.EnclaveType)
				} else {
					props.PreferredEnclaveType = nil
				}
			}

			if metadata.ResourceData.HasChange("max_size_gb") && !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "max_size_gb") {
				props.MaxSizeBytes = pointer.To(int64(config.MaxSizeGB * 1073741824))
			}

			if metadata.ResourceData.HasChange("max_size_bytes") && !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "max_size_bytes") {
				props.MaxSizeBytes = pointer.To(config.MaxSizeBytes)
			}

			if metadata.ResourceData.HasChange("high_availability_replica_count") && !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "high_availability_replica_count") {
				props.HighAvailabilityReplicaCount = pointer.To(config.HighAvailabilityReplicaCount)
			}

			if metadata.ResourceData.HasChanges("per_database_settings.0.min_capacity", "per_database_settings.0.max_capacity") && len(config.PerDatabaseSettings) > 0 {
				if props.PerDatabaseSettings == nil {
					props.PerDatabaseSettings = &elasticpools.ElasticPoolPerDatabaseSettings{}
				}

				if metadata.ResourceData.HasChange("per_database_settings.0.min_capacity") {
					props.PerDatabaseSettings.MinCapacity = pointer.To(config.PerDatabaseSettings[0].MinCapacity)
				}

				if metadata.ResourceData.HasChange("per_database_settings.0.max_capacity") {
					props.PerDatabaseSettings.MaxCapacity = pointer.To(config.PerDatabaseSettings[0].MaxCapacity)
				}
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, model); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
