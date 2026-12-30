change "resource-fix" {
  body = "`azurerm_virtual_desktop_scaling_plan` - normalize the casing of `host_pool.hostpool_id` on read to prevent a persistent diff"
}
