change "resource-fix" {
  body = "`azurerm_data_protection_backup_instance_blob_storage` - return an error when `storage_account_container_names` is not specified and the backup policy has `vault_default_retention_duration` set"
}
