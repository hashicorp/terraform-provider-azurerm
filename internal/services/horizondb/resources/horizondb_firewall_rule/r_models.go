// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_firewall_rule

type HorizondbFirewallRuleResourceModel struct {
	Name            string `tfschema:"name"`
	HorizondbPoolId string `tfschema:"horizondb_pool_id"`
	EndIpAddress    string `tfschema:"end_ip_address"`
	StartIpAddress  string `tfschema:"start_ip_address"`
}

func (Resource) ModelObject() any {
	return &HorizondbFirewallRuleResourceModel{}
}
