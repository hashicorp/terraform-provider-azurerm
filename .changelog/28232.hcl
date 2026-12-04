change "resource-fix" {
  body = "`azurerm_static_web_app` - Remove the default value of `public_network_access_enabled` (`true`) to honor `null` (the behavior before introducing this attribute)"
}
