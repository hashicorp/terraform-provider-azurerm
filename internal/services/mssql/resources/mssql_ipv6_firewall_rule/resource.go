// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/ipv6firewallrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "resource_group_name:mssql_server_id,server_name:mssql_server_id"

type Resource struct{}

var (
	_ sdk.ResourceWithCustomizeDiff = Resource{}
	_ sdk.ResourceWithIdentity      = Resource{}
	_ sdk.ResourceWithUpdate        = Resource{}
)

func (Resource) ResourceType() string {
	return "azurerm_mssql_ipv6_firewall_rule"
}

func (Resource) Description() string {
	return "Manages an Azure SQL IPv6 Firewall Rule."
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return ipv6firewallrules.ValidateIPv6FirewallRuleID
}

func (Resource) Identity() resourceids.ResourceId {
	return &ipv6firewallrules.IPv6FirewallRuleId{}
}
