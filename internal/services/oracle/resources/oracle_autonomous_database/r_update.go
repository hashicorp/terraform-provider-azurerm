// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_autonomous_database

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleclient.From(metadata.Client).OracleClient.AutonomousDatabases
			id, err := autonomousdatabases.ParseAutonomousDatabaseID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var model AutonomousDatabaseRegularResourceModel
			if err = metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding err: %+v", err)
			}

			if _, err = client.Get(ctx, *id); err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			// Check what needs to be updated
			needsGeneralUpdate := r.hasGeneralUpdates(metadata)
			needsMaintenancePatchLevelUpdate := metadata.ResourceData.HasChange("maintenance_patch_level")
			needsBackupScheduleUpdate := metadata.ResourceData.HasChange("long_term_backup_schedule")
			needsPasswordUpdate := metadata.ResourceData.HasChange("admin_password")
			needsBackupRetentionDaysUpdate := metadata.ResourceData.HasChange("backup_retention_period_in_days")

			// Step 1: Handle general updates (everything except backup schedule)
			if needsGeneralUpdate {
				generalUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{},
				}

				if metadata.ResourceData.HasChange("tags") {
					generalUpdate.Tags = pointer.To(model.Tags)
				}
				// Only send the configured unit: the other value may have been computed from the previous state.
				if !features.SixPointOh() && !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "data_storage_size_in_tbs") {
					if metadata.ResourceData.HasChange("data_storage_size_in_tbs") {
						generalUpdate.Properties.DataStorageSizeInTbs = pointer.To(model.DataStorageSizeInTbs)
					}
				} else if metadata.ResourceData.HasChange("data_storage_size_in_gb") {
					generalUpdate.Properties.DataStorageSizeInGbs = pointer.To(model.DataStorageSizeInGb)
				}
				if metadata.ResourceData.HasChange("compute_count") {
					generalUpdate.Properties.ComputeCount = pointer.To(model.ComputeCount)
				}
				if metadata.ResourceData.HasChange("auto_scaling_enabled") {
					generalUpdate.Properties.IsAutoScalingEnabled = pointer.To(model.AutoScalingEnabled)
				}
				if metadata.ResourceData.HasChange("auto_scaling_for_storage_enabled") {
					generalUpdate.Properties.IsAutoScalingForStorageEnabled = pointer.To(model.AutoScalingForStorageEnabled)
				}
				if metadata.ResourceData.HasChange("allowed_ips") {
					generalUpdate.Properties.WhitelistedIPs = pointer.To(model.AllowedIps)
				}
				if err := client.UpdateThenPoll(ctx, *id, generalUpdate); err != nil {
					return fmt.Errorf("updating general properties for %s: %+v", *id, err)
				}
			}

			if needsMaintenancePatchLevelUpdate {
				// The service returns AUTONOMOUS_DATABASE_UPDATE_FAILED when this value is included with general property updates.
				maintenancePatchLevelUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{
						AutonomousMaintenanceScheduleType: pointer.ToEnum[autonomousdatabases.AutonomousMaintenanceScheduleType](model.MaintenancePatchLevel),
					},
				}

				if err := client.UpdateThenPoll(ctx, *id, maintenancePatchLevelUpdate); err != nil {
					return fmt.Errorf("updating maintenance patch level for %s: %+v", *id, err)
				}
			}

			// update password
			if needsPasswordUpdate {
				passwordUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{
						AdminPassword: pointer.To(model.AdminPassword),
					},
				}

				if err := client.UpdateThenPoll(ctx, *id, passwordUpdate); err != nil {
					return fmt.Errorf("updating Admin password for %s: %+v", *id, err)
				}
			}

			if needsBackupRetentionDaysUpdate {
				backupRetentionDaysUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{
						BackupRetentionPeriodInDays: pointer.To(model.BackupRetentionPeriodInDays),
					},
				}

				if err := client.UpdateThenPoll(ctx, *id, backupRetentionDaysUpdate); err != nil {
					return fmt.Errorf("updating `backup_retention_period_in_days` for %s: %+v", *id, err)
				}
			}

			// Step 2: Handle backup schedule update separately
			if needsBackupScheduleUpdate {
				backupUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{
						LongTermBackupSchedule: expandLongTermBackupSchedule(model.LongTermBackUpSchedule),
					},
				}

				if err := client.UpdateThenPoll(ctx, *id, backupUpdate); err != nil {
					return fmt.Errorf("updating backup schedule for %s: %+v", *id, err)
				}
			}

			return nil
		},
	}
}
