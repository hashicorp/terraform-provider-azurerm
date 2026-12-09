// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lb_backend_address_pool_test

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

func TestAccLbBackendAddressPool_listByLoadBalancerID(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_lb_backend_address_pool", "list")
	r := LbBackendAddressPoolResource{}

	acceptance.Test(t, resource.TestCase{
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
					querycheck.ExpectLength("azurerm_lb_backend_address_pool.list", 3),
					querycheck.ExpectIdentity(
						"azurerm_lb_backend_address_pool.list",
						map[string]knownvalue.Check{
							"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
							"resource_group_name": knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"load_balancer_name":  knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"name":                knownvalue.StringRegexp(regexp.MustCompile("acctestpool")),
						},
					),
				},
			},
		},
	})
}

func (r LbBackendAddressPoolResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_lb_backend_address_pool" "test" {
  count           = 3
  name            = "acctestpool${count.index}"
  loadbalancer_id = azurerm_lb.test.id
}
`, r.template(data))
}

func (r LbBackendAddressPoolResource) basicQuery() string {
	return `
list "azurerm_lb_backend_address_pool" "list" {
  provider = azurerm
  config {
    load_balancer_id = azurerm_lb.test.id
  }
}
`
}
