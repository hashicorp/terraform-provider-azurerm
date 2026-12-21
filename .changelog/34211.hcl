change "resource-fix" {
  body = "`azurerm_mssql_elasticpool` - correctly validate `max_size_bytes` values that are not a whole number of gigabytes"
}
change "resource-fix" {
  body = "Data Source: `azurerm_mssql_elasticpool` - correctly compute the `max_size_gb` attribute when `max_size_bytes` is not a whole number of gigabytes"
}
