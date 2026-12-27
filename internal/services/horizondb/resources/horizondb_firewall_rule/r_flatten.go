// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_firewall_rule

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/firewallrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) flatten(metadata sdk.ResourceMetaData, id *firewallrules.FirewallRuleId, model *firewallrules.FirewallRule) error {
	if model == nil || model.Properties == nil {
		return fmt.Errorf("retrieving %s: firewall rule properties are missing", id)
	}

	state := HorizondbFirewallRuleResourceModel{
		Name:            id.FirewallRuleName,
		HorizondbPoolId: firewallrules.NewPoolID(id.SubscriptionId, id.ResourceGroupName, id.ClusterName, id.PoolName).ID(),
		StartIpAddress:  model.Properties.StartIPAddress,
		EndIpAddress:    model.Properties.EndIPAddress,
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
