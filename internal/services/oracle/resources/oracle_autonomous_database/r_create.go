// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_autonomous_database

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 120 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleclient.From(metadata.Client).OracleClient.AutonomousDatabases
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var model AutonomousDatabaseRegularResourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}

			id := autonomousdatabases.NewAutonomousDatabaseID(subscriptionId,
				model.ResourceGroupName,
				model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			properties := &autonomousdatabases.AutonomousDatabaseProperties{
				AdminPassword:                     pointer.To(model.AdminPassword),
				BackupRetentionPeriodInDays:       pointer.To(model.BackupRetentionPeriodInDays),
				CharacterSet:                      pointer.To(model.CharacterSet),
				ComputeCount:                      pointer.To(model.ComputeCount),
				ComputeModel:                      pointer.ToEnum[autonomousdatabases.ComputeModel](model.ComputeModel),
				DataBaseType:                      "Regular",
				DbWorkload:                        pointer.ToEnum[autonomousdatabases.WorkloadType](model.DbWorkload),
				DbVersion:                         pointer.To(model.DbVersion),
				DisplayName:                       pointer.To(model.DisplayName),
				IsAutoScalingEnabled:              pointer.To(model.AutoScalingEnabled),
				IsAutoScalingForStorageEnabled:    pointer.To(model.AutoScalingForStorageEnabled),
				IsMtlsConnectionRequired:          pointer.To(model.MtlsConnectionRequired),
				LicenseModel:                      pointer.ToEnum[autonomousdatabases.LicenseModel](model.LicenseModel),
				NcharacterSet:                     pointer.To(model.NationalCharacterSet),
				AutonomousMaintenanceScheduleType: pointer.ToEnum[autonomousdatabases.AutonomousMaintenanceScheduleType](model.MaintenancePatchLevel),
				WhitelistedIPs:                    pointer.To(model.AllowedIps),
			}

			// Only send the configured unit: the other value may have been computed from the previous state.
			if !features.SixPointOh() && !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "data_storage_size_in_tbs") {
				properties.DataStorageSizeInTbs = pointer.To(model.DataStorageSizeInTbs)
			} else {
				properties.DataStorageSizeInGbs = pointer.To(model.DataStorageSizeInGb)
			}

			if len(model.CustomerContacts) > 0 {
				properties.CustomerContacts = pointer.To(expandAdbsCustomerContacts(model.CustomerContacts))
			}

			if model.SubnetId != "" {
				properties.SubnetId = pointer.To(model.SubnetId)
			}

			if model.VnetId != "" {
				properties.VnetId = pointer.To(model.VnetId)
			}

			param := autonomousdatabases.AutonomousDatabase{
				Name:       pointer.To(model.Name),
				Location:   location.Normalize(model.Location),
				Tags:       pointer.To(model.Tags),
				Properties: properties,
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, metadata.SetIDCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}
			metadata.SetID(id)

			if len(model.LongTermBackUpSchedule) > 0 {
				backupUpdate := autonomousdatabases.AutonomousDatabaseUpdate{
					Properties: &autonomousdatabases.AutonomousDatabaseUpdateProperties{
						LongTermBackupSchedule: expandLongTermBackupSchedule(model.LongTermBackUpSchedule),
					},
				}
				if err := client.UpdateThenPoll(ctx, id, backupUpdate); err != nil {
					return fmt.Errorf("configuring backup schedule for %s: %+v", id, err)
				}
			}
			return nil
		},
	}
}

func expandAdbsCustomerContacts(customerContactsList []string) []autonomousdatabases.CustomerContact {
	customerContacts := make([]autonomousdatabases.CustomerContact, 0, len(customerContactsList))
	for _, customerContact := range customerContactsList {
		customerContacts = append(customerContacts, autonomousdatabases.CustomerContact{
			Email: customerContact,
		})
	}
	return customerContacts
}

func expandLongTermBackupSchedule(input []helpers.LongTermBackUpScheduleDetails) *autonomousdatabases.LongTermBackUpScheduleDetails {
	if len(input) == 0 {
		return nil
	}
	schedule := input[0]
	return &autonomousdatabases.LongTermBackUpScheduleDetails{
		RepeatCadence:         pointer.ToEnum[autonomousdatabases.RepeatCadenceType](schedule.RepeatCadence),
		TimeOfBackup:          pointer.To(schedule.TimeOfBackup),
		RetentionPeriodInDays: pointer.To(schedule.RetentionPeriodInDays),
		IsDisabled:            pointer.To(!schedule.Enabled),
	}
}
