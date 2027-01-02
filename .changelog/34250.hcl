change "resource-fix" {
  body = "`azurerm_linux_web_app` - fix an issue where updating `app_settings` restarted the app more than once"
}
change "resource-fix" {
  body = "`azurerm_linux_web_app` - fix an issue where updating only `service_plan_id` reset `site_config.health_check_eviction_time_in_min`"
}
change "resource-fix" {
  body = "`azurerm_linux_web_app_slot` - fix an issue where updating `app_settings` restarted the slot more than once"
}
