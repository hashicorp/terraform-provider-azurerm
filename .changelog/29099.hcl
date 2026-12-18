change "new-property" {
  body = "`azurerm_function_app_flex_consumption` - add support for the `backend_storage` and `deployment_storage` blocks"
}

change "new-property" {
  body = "`azurerm_function_app_flex_consumption` - add support for the `key_vault_reference_identity_id` property"
}

change "resource-fix" {
  body = "`azurerm_function_app_flex_consumption` - when identity-based storage authentication is used, the next apply replaces an `AzureWebJobsStorage` App Setting that has an empty `AccountKey` with `AzureWebJobsStorage__accountName`"
}
