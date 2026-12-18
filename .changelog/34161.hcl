change "resource-fix" {
  body = "`azurerm_servicebus_subscription` - fix a perpetual diff when `lock_duration`, `auto_delete_on_idle` or `default_message_ttl` is set in a long ISO 8601 form such as `P0DT0H3M0S`"
}
