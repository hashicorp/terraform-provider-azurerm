// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/ipv6firewallrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) flatten(metadata sdk.ResourceMetaData, id *ipv6firewallrules.IPv6FirewallRuleId, model *ipv6firewallrules.IPv6FirewallRule) error {
	state := MssqlIPv6FirewallRuleModel{
		Name:          id.Ipv6FirewallRuleName,
		MssqlServerId: commonids.NewSqlServerID(id.SubscriptionId, id.ResourceGroupName, id.ServerName).ID(),
	}

	if model != nil && model.Properties != nil {
		state.EndIPv6Address = pointer.From(model.Properties.EndIPv6Address)
		state.StartIPv6Address = pointer.From(model.Properties.StartIPv6Address)
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
