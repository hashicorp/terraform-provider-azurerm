change "provider-fix" {
  body = "`azurerm_cosmosdb_account` - fix bug where the authentication only updates are skipped"
}

change "breaking" {
  body = "`azurerm_cosmosdb_account` - change `virtual_network_rule` to `virtual_network_subnet_ids` and `virtual_network_subnet_ids_ignore_missing_vnet_service_endpoint` to accept subnet ids in batch"
}
