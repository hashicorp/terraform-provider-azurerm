// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/publicmaintenanceconfigurations"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/elasticpools"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceMsSqlElasticPoolUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := mssqlclient.From(meta).ElasticPoolsClient
	ctx, cancel := timeouts.ForUpdate(meta, d)
	defer cancel()

	id, err := commonids.ParseSqlElasticPoolID(d.Id())
	if err != nil {
		return err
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

	if d.HasChange("sku") {
		model.Sku = expandMsSqlElasticPoolSku(d)
	}

	if d.HasChange("tags") {
		model.Tags = tags.Expand(d.Get("tags").(map[string]any))
	}

	if d.HasChange("maintenance_configuration_name") {
		maintenanceConfigId := publicmaintenanceconfigurations.NewPublicMaintenanceConfigurationID(id.SubscriptionId, d.Get("maintenance_configuration_name").(string))
		props.MaintenanceConfigurationId = pointer.To(maintenanceConfigId.ID())
	}

	if d.HasChange("license_type") {
		props.LicenseType = pointer.ToEnum[elasticpools.ElasticPoolLicenseType](d.Get("license_type").(string))
	}

	if d.HasChange("zone_redundant") {
		props.ZoneRedundant = pointer.To(d.Get("zone_redundant").(bool))
	}

	if d.HasChange("enclave_type") {
		if v, ok := d.GetOk("enclave_type"); ok && v.(string) != "" {
			props.PreferredEnclaveType = pointer.ToEnum[elasticpools.AlwaysEncryptedEnclaveType](v.(string))
		} else {
			props.PreferredEnclaveType = nil
		}
	}

	if d.HasChange("max_size_gb") {
		if !pluginsdk.IsExplicitlyNullInConfig(d, "max_size_gb") {
			props.MaxSizeBytes = pointer.To(int64(d.Get("max_size_gb").(float64) * 1073741824))
		}
	}

	if d.HasChange("max_size_bytes") {
		if !pluginsdk.IsExplicitlyNullInConfig(d, "max_size_bytes") {
			props.MaxSizeBytes = pointer.To(int64(d.Get("max_size_bytes").(int)))
		}
	}

	if d.HasChange("high_availability_replica_count") && !pluginsdk.IsExplicitlyNullInConfig(d, "high_availability_replica_count") {
		props.HighAvailabilityReplicaCount = pointer.To(int64(d.Get("high_availability_replica_count").(int)))
	}

	if d.HasChanges("per_database_settings.0.min_capacity", "per_database_settings.0.max_capacity") {
		if props.PerDatabaseSettings == nil {
			props.PerDatabaseSettings = &elasticpools.ElasticPoolPerDatabaseSettings{}
		}

		if d.HasChange("per_database_settings.0.min_capacity") {
			props.PerDatabaseSettings.MinCapacity = pointer.To(d.Get("per_database_settings.0.min_capacity").(float64))
		}

		if d.HasChange("per_database_settings.0.max_capacity") {
			props.PerDatabaseSettings.MaxCapacity = pointer.To(d.Get("per_database_settings.0.max_capacity").(float64))
		}
	}

	if err := client.CreateOrUpdateThenPoll(ctx, *id, model); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	return resourceMsSqlElasticPoolRead(d, meta)
}
