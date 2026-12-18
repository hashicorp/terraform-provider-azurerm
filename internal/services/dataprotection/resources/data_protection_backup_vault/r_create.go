// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_vault

import (
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/backupvaultresources"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataProtectionBackupVaultCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	subscriptionId := account.From(meta).SubscriptionId
	client := dataprotectionclient.From(meta).BackupVaultClient
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	resourceGroup := d.Get("resource_group_name").(string)

	encryptionEnabledWithSystemAssignedIdentity := false
	id := backupvaultresources.NewBackupVaultID(subscriptionId, resourceGroup, name)
	existing, err := client.BackupVaultsGet(ctx, id)

	if d.IsNewResource() {
		if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
			if err != nil {
				if !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for existing DataProtection BackupVault (%q): %+v", id, err)
				}
			}
			if !response.WasNotFound(existing.HttpResponse) {
				return tf.ImportAsExistsError("azurerm_data_protection_backup_vault", id.ID())
			}
		}
	} else {
		if securitySettings := existing.Model.Properties.SecuritySettings; securitySettings != nil {
			if encryptionSettings := securitySettings.EncryptionSettings; encryptionSettings != nil {
				if kekIdentity := encryptionSettings.KekIdentity; kekIdentity != nil && *kekIdentity.IdentityType == backupvaultresources.IdentityTypeSystemAssigned {
					encryptionEnabledWithSystemAssignedIdentity = true
				}
			}
		}
	}

	expandedIdentity, err := expandBackupVaultDppIdentityDetails(d.Get("identity").([]any))
	if err != nil {
		return fmt.Errorf("expanding `identity`: %+v", err)
	}

	parameters := backupvaultresources.BackupVaultResource{
		Location: location.Normalize(d.Get("location").(string)),
		Properties: backupvaultresources.BackupVault{
			StorageSettings: []backupvaultresources.StorageSetting{
				{
					DatastoreType: pointer.ToEnum[backupvaultresources.StorageSettingStoreTypes](d.Get("datastore_type").(string)),
					Type:          pointer.ToEnum[backupvaultresources.StorageSettingTypes](d.Get("redundancy").(string)),
				},
			},
			SecuritySettings: &backupvaultresources.SecuritySettings{
				SoftDeleteSettings: &backupvaultresources.SoftDeleteSettings{
					State: pointer.ToEnum[backupvaultresources.SoftDeleteState](d.Get("soft_delete").(string)),
				},
				ImmutabilitySettings: &backupvaultresources.ImmutabilitySettings{
					State: pointer.ToEnum[backupvaultresources.ImmutabilityState](d.Get("immutability").(string)),
				},
			},
		},
		Identity: expandedIdentity,
		Tags:     expandTags(d.Get("tags").(map[string]any)),
	}

	alertsForAllJobFailures := backupvaultresources.AlertsStateDisabled
	if d.Get("alerts_for_all_job_failures_enabled").(bool) {
		alertsForAllJobFailures = backupvaultresources.AlertsStateEnabled
	}
	parameters.Properties.MonitoringSettings = &backupvaultresources.MonitoringSettings{
		AzureMonitorAlertSettings: &backupvaultresources.AzureMonitorAlertSettings{
			AlertsForAllJobFailures: pointer.To(alertsForAllJobFailures),
		},
	}

	if !features.SixPointOh() {
		if pluginsdk.IsExplicitlyNullInConfig(d, "alerts_for_all_job_failures_enabled") {
			parameters.Properties.MonitoringSettings = nil
		}
	}

	if !pluginsdk.IsExplicitlyNullInConfig(d, "cross_region_restore_enabled") {
		parameters.Properties.FeatureSettings = &backupvaultresources.FeatureSettings{
			CrossRegionRestoreSettings: &backupvaultresources.CrossRegionRestoreSettings{},
		}
		if d.Get("cross_region_restore_enabled").(bool) {
			parameters.Properties.FeatureSettings.CrossRegionRestoreSettings.State = pointer.To(backupvaultresources.CrossRegionRestoreStateEnabled)
		} else {
			parameters.Properties.FeatureSettings.CrossRegionRestoreSettings.State = pointer.To(backupvaultresources.CrossRegionRestoreStateDisabled)
		}
	}

	if v, ok := d.GetOk("retention_duration_in_days"); ok {
		parameters.Properties.SecuritySettings.SoftDeleteSettings.RetentionDurationInDays = pointer.To(v.(float64))
	}

	if v, ok := d.GetOk("encryption_settings"); ok {
		if encryptionEnabledWithSystemAssignedIdentity {
			log.Printf("[INFO] Customer Managed Keys settings in `encryption_settings` block of `azurerm_data_protection_backup_vault` resource will overwrite settings of `azurerm_data_protection_backup_vault_customer_managed_key` resource. If `azurerm_data_protection_backup_vault_customer_managed_key` resource exists in Terraform configurations, please remove it to avoid confusion.")
		}

		encryptionSettings, err := expandBackupVaultEncryptionSettings(v.([]any))
		if err != nil {
			return err
		}

		parameters.Properties.SecuritySettings.EncryptionSettings = encryptionSettings
	}

	if d.IsNewResource() {
		if err := client.BackupVaultsCreateOrUpdateCallbackThenPoll(ctx, id, parameters, backupvaultresources.DefaultBackupVaultsCreateOrUpdateOperationOptions(), sdk.SetIDAndIdentityCallback(meta, &id, d)); err != nil {
			return fmt.Errorf("creating %s: %+v", id, err)
		}

		d.SetId(id.ID())
		if err := pluginsdk.SetResourceIdentityData(d, &id); err != nil {
			return err
		}
	} else {
		if err := client.BackupVaultsCreateOrUpdateThenPoll(ctx, id, parameters, backupvaultresources.DefaultBackupVaultsCreateOrUpdateOperationOptions()); err != nil {
			return fmt.Errorf("updating %s: %+v", id, err)
		}
	}

	return resourceDataProtectionBackupVaultRead(d, meta)
}

func expandBackupVaultDppIdentityDetails(input []any) (*backupvaultresources.DppIdentityDetails, error) {
	config, err := identity.ExpandSystemAndUserAssignedMap(input)
	if err != nil {
		return nil, err
	}

	identity := backupvaultresources.DppIdentityDetails{
		Type: pointer.To(string(config.Type)),
	}

	if len(config.IdentityIds) > 0 {
		identityIds := make(map[string]backupvaultresources.UserAssignedIdentity, len(config.IdentityIds))
		for id := range config.IdentityIds {
			identityIds[id] = backupvaultresources.UserAssignedIdentity{}
		}
		identity.UserAssignedIdentities = pointer.To(identityIds)
	}

	return &identity, nil
}

func expandBackupVaultEncryptionSettings(input []any) (*backupvaultresources.EncryptionSettings, error) {
	if len(input) == 0 || input[0] == nil {
		return nil, nil
	}

	v := input[0].(map[string]any)
	output := &backupvaultresources.EncryptionSettings{
		KekIdentity: &backupvaultresources.CmkKekIdentity{
			IdentityId:   pointer.To(v["identity_id"].(string)),
			IdentityType: pointer.To(backupvaultresources.IdentityTypeUserAssigned),
		},
		State: pointer.To(backupvaultresources.EncryptionStateEnabled),
	}

	keyId, err := keyvault.ParseNestedItemID(v["key_vault_key_id"].(string), keyvault.VersionTypeAny, keyvault.NestedItemTypeKey)
	if err != nil {
		return nil, err
	}

	output.KeyVaultProperties = &backupvaultresources.CmkKeyVaultProperties{
		KeyUri: pointer.To(keyId.ID()),
	}

	if v["infrastructure_encryption_enabled"].(bool) {
		output.InfrastructureEncryption = pointer.To(backupvaultresources.InfrastructureEncryptionStateEnabled)
	} else {
		output.InfrastructureEncryption = pointer.To(backupvaultresources.InfrastructureEncryptionStateDisabled)
	}

	return output, nil
}
