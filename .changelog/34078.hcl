change "resource-enhancement" {
  body = "`azurerm_cdn_frontdoor_firewall_policy` - make the `managed_rule.action` property optional"
}
change "resource-fix" {
  body = "`azurerm_cdn_frontdoor_firewall_policy` - allow omitting `managed_rule.action` for bot rule sets"
}
