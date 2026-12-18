// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccMssqlIpv6FirewallRule_listByServerID(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_ipv6_firewall_rule", "testlist")
	r := MssqlIpv6FirewallRuleResource{}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.basicList(data),
			},
			{
				Query:  true,
				Config: r.basicQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("azurerm_mssql_ipv6_firewall_rule.list", 3),
					querycheck.ExpectIdentity(
						"azurerm_mssql_ipv6_firewall_rule.list",
						map[string]knownvalue.Check{
							"name":                knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"resource_group_name": knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"server_name":         knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
						},
					),
				},
			},
		},
	})
}

func (r MssqlIpv6FirewallRuleResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_ipv6_firewall_rule" "test" {
  count = 3

  name               = "acctest-ipv6fw-%[2]d-${count.index}"
  mssql_server_id    = azurerm_mssql_server.test.id
  start_ipv6_address = "2001:0db8:0000:0000:0000:0000:0000:000${count.index}"
  end_ipv6_address   = "2001:0db8:0000:0000:0000:0000:0000:000${count.index}"
}
`, r.template(data), data.RandomInteger)
}

func (MssqlIpv6FirewallRuleResource) basicQuery() string {
	return `
list "azurerm_mssql_ipv6_firewall_rule" "list" {
  provider = azurerm
  config {
    mssql_server_id = azurerm_mssql_server.test.id
  }
}
`
}
