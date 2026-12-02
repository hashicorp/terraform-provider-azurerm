change "resource-fix" {
  body = "`azurerm_oracle_autonomous_database` - fix AJD creation by omitting character-set properties from create requests and rejecting explicitly configured character sets during planning"
}
