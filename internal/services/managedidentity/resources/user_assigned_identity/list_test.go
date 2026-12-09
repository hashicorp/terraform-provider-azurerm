// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package user_assigned_identity_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccUserAssignedIdentity_list(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_user_assigned_identity", "test")
	r := UserAssignedIdentityResource{}
	resourceName := fmt.Sprintf("acctestuai-0-%d", data.RandomInteger)
	resourceGroupName := fmt.Sprintf("acctestrg-%d", data.RandomInteger)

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
				// ExpectIdentity is intentionally omitted here: the subscription-wide list API has eventual consistency on large subscriptions
				// (e.g. TeamCity), where newly-created resources may not appear for several minutes. Identity is validated in the
				// resource-group-scoped step below, which is fully deterministic.
				Query:  true,
				Config: r.subscriptionListQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLengthAtLeast("azurerm_user_assigned_identity.list", 3),
				},
			},
			{
				Query:  true,
				Config: r.resourceGroupListQuery(data),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("azurerm_user_assigned_identity.list", 3),
					querycheck.ExpectIdentity("azurerm_user_assigned_identity.list", map[string]knownvalue.Check{
						"name":                knownvalue.StringExact(resourceName),
						"resource_group_name": knownvalue.StringExact(resourceGroupName),
						"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
					}),
				},
			},
		},
	})
}

func (UserAssignedIdentityResource) basicList(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestrg-%[1]d"
  location = "%[2]s"
}

resource "azurerm_user_assigned_identity" "test" {
  count = 3

  name                = "acctestuai-${count.index}-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}
`, data.RandomInteger, data.Locations.Primary)
}

func (UserAssignedIdentityResource) subscriptionListQuery() string {
	return `
list "azurerm_user_assigned_identity" "list" {
  provider = azurerm
}
`
}

func (UserAssignedIdentityResource) resourceGroupListQuery(data acceptance.TestData) string {
	return fmt.Sprintf(`
list "azurerm_user_assigned_identity" "list" {
  provider = azurerm
  config {
    resource_group_name = "acctestrg-%[1]d"
  }
}
`, data.RandomInteger)
}
