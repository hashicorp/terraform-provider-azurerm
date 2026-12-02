## Example: Azure Firewall Policy (Complete)

This example provisions an `azurerm_firewall_policy` demonstrating **every optional configuration block** supported by the resource, including:

* `dns` - custom DNS proxy servers
* `identity` - a User Assigned Managed Identity
* `insights` - diagnostics sent to a Log Analytics Workspace
* `intrusion_detection` - IDPS mode, signature overrides, traffic bypass rules, and private ranges
* `threat_intelligence_allowlist` - FQDNs and IP addresses excluded from threat detection
* `tls_certificate` - a Key Vault-backed certificate for TLS inspection
* `explicit_proxy` - an explicit proxy configuration backed by a PAC file hosted in Azure Storage
* `private_ip_ranges`, `auto_learn_private_ranges_enabled`, `sql_redirect_allowed`, `tags`

## Creates

1. A Resource Group
2. A Log Analytics Workspace (for `insights`)
3. A User Assigned Identity (for `identity`)
4. A Key Vault with access policies and a self-signed Certificate (for `tls_certificate`)
5. A Storage Account, Container and Blob hosting a PAC file (for `explicit_proxy`)
6. An [Azure Firewall Policy](https://learn.microsoft.com/azure/firewall-manager/policy-overview) (Premium SKU) with all optional blocks configured

## Notes

* The Premium SKU is required to use `intrusion_detection`.
* `base_policy_id` (policy inheritance) is intentionally not covered here, since it requires provisioning a second, separate Firewall Policy - see the main [resource documentation](../../website/docs/r/firewall_policy.html.markdown) for its usage.
