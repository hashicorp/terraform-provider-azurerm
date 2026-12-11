// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/ipv6firewallrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MssqlIpv6FirewallRuleResource struct{}

func TestAccMssqlIpv6FirewallRule_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_ipv6_firewall_rule", "test")
	r := MssqlIpv6FirewallRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMssqlIpv6FirewallRule_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_ipv6_firewall_rule", "test")
	r := MssqlIpv6FirewallRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccMssqlIpv6FirewallRule_compressed(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_ipv6_firewall_rule", "test")
	r := MssqlIpv6FirewallRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.compressed(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMssqlIpv6FirewallRule_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_ipv6_firewall_rule", "test")
	r := MssqlIpv6FirewallRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.updated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (MssqlIpv6FirewallRuleResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := ipv6firewallrules.ParseIPv6FirewallRuleID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := mssqlclient.From(client).IPv6FirewallRulesClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}

		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (MssqlIpv6FirewallRuleResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-mssql-%[1]d"
  location = "%[2]s"
}

resource "azurerm_mssql_server" "test" {
  name                         = "acctestsqlserver%[1]d"
  resource_group_name          = azurerm_resource_group.test.name
  location                     = azurerm_resource_group.test.location
  version                      = "12.0"
  administrator_login          = "msincredible"
  administrator_login_password = "P@55W0rD!!%[3]s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (r MssqlIpv6FirewallRuleResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_ipv6_firewall_rule" "test" {
  name               = "acctest-ipv6fw-%[2]d"
  mssql_server_id    = azurerm_mssql_server.test.id
  start_ipv6_address = "2001:0db8:0000:0000:0000:0000:0000:0001"
  end_ipv6_address   = "2001:0db8:0000:0000:0000:0000:0000:0001"
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlIpv6FirewallRuleResource) updated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_ipv6_firewall_rule" "test" {
  name               = "acctest-ipv6fw-%[2]d"
  mssql_server_id    = azurerm_mssql_server.test.id
  start_ipv6_address = "2001:0db8:0000:0000:0000:0000:0000:0010"
  end_ipv6_address   = "2001:0db8:0000:0000:0000:0000:0000:0020"
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlIpv6FirewallRuleResource) compressed(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_ipv6_firewall_rule" "test" {
  name               = "acctest-ipv6fw-%[2]d"
  mssql_server_id    = azurerm_mssql_server.test.id
  start_ipv6_address = "2001:db8::1"
  end_ipv6_address   = "2001:DB8::10"
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlIpv6FirewallRuleResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_ipv6_firewall_rule" "import" {
  name               = azurerm_mssql_ipv6_firewall_rule.test.name
  mssql_server_id    = azurerm_mssql_ipv6_firewall_rule.test.mssql_server_id
  start_ipv6_address = azurerm_mssql_ipv6_firewall_rule.test.start_ipv6_address
  end_ipv6_address   = azurerm_mssql_ipv6_firewall_rule.test.end_ipv6_address
}
`, r.basic(data))
}
