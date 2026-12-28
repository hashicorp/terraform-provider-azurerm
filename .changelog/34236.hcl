change "resource-fix" {
  body = "`azurerm_mssql_elasticpool` - fix potential panics during read when `max_size_bytes`, `maintenance_configuration_name`, or `per_database_settings` are not returned by the API"
}
change "resource-fix" {
  body = "Data Source: `azurerm_mssql_elasticpool` - fix a potential panic when `max_size_bytes` is not returned by the API"
}
