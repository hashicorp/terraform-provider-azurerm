// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_vault

import (
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/backupvaultresources"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataProtectionBackupVaultRead(d *pluginsdk.ResourceData, meta any) error {
	client := dataprotectionclient.From(meta).BackupVaultClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := backupvaultresources.ParseBackupVaultID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.BackupVaultsGet(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[INFO] DataProtection BackupVault %q does not exist - removing from state", d.Id())
			d.SetId("")
			return nil
		}
		return fmt.Errorf("retrieving DataProtection BackupVault (%q): %+v", id, err)
	}
	d.Set("name", id.BackupVaultName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(pointer.To(model.Location)))
		props := model.Properties

		if len(props.StorageSettings) > 0 {
			d.Set("datastore_type", pointer.FromEnum(props.StorageSettings[0].DatastoreType))
			d.Set("redundancy", pointer.FromEnum(props.StorageSettings[0].Type))
		}

		immutability := backupvaultresources.ImmutabilityStateDisabled
		if securitySetting := model.Properties.SecuritySettings; securitySetting != nil {
			if immutabilitySettings := securitySetting.ImmutabilitySettings; immutabilitySettings != nil {
				if immutabilitySettings.State != nil {
					immutability = *immutabilitySettings.State
				}
			}
			if softDelete := securitySetting.SoftDeleteSettings; softDelete != nil {
				d.Set("soft_delete", pointer.FromEnum(softDelete.State))
				d.Set("retention_duration_in_days", pointer.From(softDelete.RetentionDurationInDays))
			}

			d.Set("encryption_settings", pointer.From(flattenBackupVaultEncryptionSettings(securitySetting.EncryptionSettings)))
		}
		d.Set("immutability", string(immutability))

		alertsForAllJobFailures := false
		if monitoringSetting := model.Properties.MonitoringSettings; monitoringSetting != nil {
			if alertSettings := monitoringSetting.AzureMonitorAlertSettings; alertSettings != nil {
				if pointer.From(alertSettings.AlertsForAllJobFailures) == backupvaultresources.AlertsStateEnabled {
					alertsForAllJobFailures = true
				}
			}
		}
		d.Set("alerts_for_all_job_failures_enabled", alertsForAllJobFailures)

		crossRegionStoreEnabled := false
		if featureSetting := model.Properties.FeatureSettings; featureSetting != nil {
			if crossRegionRestore := featureSetting.CrossRegionRestoreSettings; crossRegionRestore != nil {
				if pointer.From(crossRegionRestore.State) == backupvaultresources.CrossRegionRestoreStateEnabled {
					crossRegionStoreEnabled = true
				}
			}
		}
		d.Set("cross_region_restore_enabled", crossRegionStoreEnabled)

		identity, err := flattenBackupVaultDppIdentityDetails(model.Identity)
		if err != nil {
			return err
		}
		d.Set("identity", identity)

		if err = tags.FlattenAndSet(d, flattenTags(model.Tags)); err != nil {
			return err
		}
	}

	return pluginsdk.SetResourceIdentityData(d, id)
}

func flattenBackupVaultDppIdentityDetails(input *backupvaultresources.DppIdentityDetails) (*[]any, error) {
	var config *identity.SystemAndUserAssignedMap
	if input != nil {
		config = &identity.SystemAndUserAssignedMap{
			Type: identity.Type(*input.Type),
		}

		config.PrincipalId = pointer.From(input.PrincipalId)
		config.TenantId = pointer.From(input.TenantId)

		if len(pointer.From(input.UserAssignedIdentities)) > 0 {
			config.IdentityIds = make(map[string]identity.UserAssignedIdentityDetails, len(pointer.From(input.UserAssignedIdentities)))
			for k, v := range *input.UserAssignedIdentities {
				config.IdentityIds[k] = identity.UserAssignedIdentityDetails{
					ClientId:    v.ClientId,
					PrincipalId: v.PrincipalId,
				}
			}
		}
	}

	return identity.FlattenSystemAndUserAssignedMap(config)
}

func flattenBackupVaultEncryptionSettings(input *backupvaultresources.EncryptionSettings) *[]any {
	if input == nil {
		return &[]any{}
	}

	output := make(map[string]any)

	if input.KekIdentity != nil && input.KekIdentity.IdentityId != nil {
		output["identity_id"] = pointer.From(input.KekIdentity.IdentityId)
	}

	if input.KeyVaultProperties != nil && input.KeyVaultProperties.KeyUri != nil {
		output["key_vault_key_id"] = pointer.From(input.KeyVaultProperties.KeyUri)
	}

	if input.InfrastructureEncryption != nil {
		output["infrastructure_encryption_enabled"] = pointer.From(input.InfrastructureEncryption) == backupvaultresources.InfrastructureEncryptionStateEnabled
	}

	return &[]any{output}
}
