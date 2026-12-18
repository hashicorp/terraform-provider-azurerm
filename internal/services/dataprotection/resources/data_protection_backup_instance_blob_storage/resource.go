// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_instance_blob_storage

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/backupinstanceresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -resource-name data_protection_backup_instance_blob_storage -service-package-name dataprotection -properties "name" -compare-values "subscription_id:vault_id,resource_group_name:vault_id,backup_vault_name:vault_id"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Backup Instance Blob Storage.",
		Create:      resourceDataProtectionBackupInstanceBlobStorageCreateUpdate,
		Read:        resourceDataProtectionBackupInstanceBlobStorageRead,
		Update:      resourceDataProtectionBackupInstanceBlobStorageCreateUpdate,
		Delete:      resourceDataProtectionBackupInstanceBlobStorageDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingIdentity(&backupinstanceresources.BackupInstanceId{}),
		Identity: &pluginsdk.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&backupinstanceresources.BackupInstanceId{}),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(dataProtectionBackupInstanceBlobStorageSchema),

		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			// The `storage_account_container_names` can not be removed once specified.
			pluginsdk.ForceNewIfChange("storage_account_container_names", func(ctx context.Context, old, new, _ any) bool {
				return len(old.([]any)) > 0 && len(new.([]any)) == 0
			}),
		),
	}
}
