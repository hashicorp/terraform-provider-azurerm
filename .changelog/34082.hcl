change "resource-fix" {
  body = "`azurerm_api_management_backend` - fix a perpetual diff on `proxy.password`, `credentials.authorization.parameter`, `credentials.header` and `credentials.query` as the API no longer returns their values"
}
