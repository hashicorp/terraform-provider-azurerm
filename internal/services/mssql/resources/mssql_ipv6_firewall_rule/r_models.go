// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule

type MssqlIPv6FirewallRuleModel struct {
	Name             string `tfschema:"name"`
	MssqlServerId    string `tfschema:"mssql_server_id"`
	EndIPv6Address   string `tfschema:"end_ipv6_address"`
	StartIPv6Address string `tfschema:"start_ipv6_address"`
}

func (Resource) ModelObject() any {
	return &MssqlIPv6FirewallRuleModel{}
}
