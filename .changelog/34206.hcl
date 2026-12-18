change "resource-fix" {
  body = "`azurerm_redis_cache` - set default value for the `redis_configuration.maxmemory_policy` property into state when Azure omits it from the API response"
}
