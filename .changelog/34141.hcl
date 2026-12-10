change "resource-fix" {
  body = "`azurerm_cdn_frontdoor_firewall_policy` - fix length validation for `custom_rule.match_condition.match_values` to count Unicode characters instead of UTF-8 bytes"
}
