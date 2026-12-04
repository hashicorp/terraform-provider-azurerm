change "breaking" {
  body = "`azurerm_function_app_flex_consumption` - add function app backend storage option"
}
change "breaking" {
  body = "`azurerm_function_app_flex_consumption` - add function app backend storage option"
}
change "resource-fix" {
  body = "`azurerm_function_app_flex_consumption` - when identity-based storage authentication is used, the next apply replaces an `AzureWebJobsStorage` App Setting that has an empty `AccountKey` with `AzureWebJobsStorage__accountName`"
}
