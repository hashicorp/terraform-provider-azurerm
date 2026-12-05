// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccKubernetesFleetAutoUpgradeProfile_list(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_auto_upgrade_profile", "test")
	r := KubernetesFleetAutoUpgradeProfileResource{}
	listAddress := "azurerm_kubernetes_fleet_auto_upgrade_profile.list"
	fleetName := fmt.Sprintf("acctestkfm-%d", data.RandomInteger)
	resourceGroupName := fmt.Sprintf("acctest-rg-%d", data.RandomInteger)
	stableProfileName := fmt.Sprintf("acctestfaup-%d-stable", data.RandomInteger)
	rapidProfileName := fmt.Sprintf("acctestfaup-%d-rapid", data.RandomInteger)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.listConfig(data),
			},
			{
				Query:  true,
				Config: r.listQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listAddress, 2),
					querycheck.ExpectIdentity(listAddress, map[string]knownvalue.Check{
						"name":                knownvalue.StringExact(stableProfileName),
						"fleet_name":          knownvalue.StringExact(fleetName),
						"resource_group_name": knownvalue.StringExact(resourceGroupName),
						"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
					}),
					querycheck.ExpectResourceKnownValues(listAddress, queryfilter.ByDisplayName(knownvalue.StringExact(stableProfileName)), []querycheck.KnownValueCheck{
						{Path: tfjsonpath.New("name"), KnownValue: knownvalue.StringExact(stableProfileName)},
						{Path: tfjsonpath.New("channel"), KnownValue: knownvalue.StringExact("Stable")},
						{Path: tfjsonpath.New("enabled"), KnownValue: knownvalue.Bool(false)},
						{Path: tfjsonpath.New("node_image_selection_type"), KnownValue: knownvalue.StringExact("")},
						{Path: tfjsonpath.New("update_strategy_id"), KnownValue: knownvalue.StringExact("")},
					}),
					querycheck.ExpectIdentity(listAddress, map[string]knownvalue.Check{
						"name":                knownvalue.StringExact(rapidProfileName),
						"fleet_name":          knownvalue.StringExact(fleetName),
						"resource_group_name": knownvalue.StringExact(resourceGroupName),
						"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
					}),
					querycheck.ExpectResourceKnownValues(listAddress, queryfilter.ByDisplayName(knownvalue.StringExact(rapidProfileName)), []querycheck.KnownValueCheck{
						{Path: tfjsonpath.New("name"), KnownValue: knownvalue.StringExact(rapidProfileName)},
						{Path: tfjsonpath.New("channel"), KnownValue: knownvalue.StringExact("Rapid")},
						{Path: tfjsonpath.New("enabled"), KnownValue: knownvalue.Bool(false)},
						{Path: tfjsonpath.New("node_image_selection_type"), KnownValue: knownvalue.StringExact("")},
						{Path: tfjsonpath.New("update_strategy_id"), KnownValue: knownvalue.StringExact("")},
					}),
				},
			},
		},
	})
}

func (r KubernetesFleetAutoUpgradeProfileResource) listConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_kubernetes_fleet_auto_upgrade_profile" "stable" {
  name                        = "acctestfaup-%[2]d-stable"
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
  channel                     = "Stable"
  enabled                     = false
}

resource "azurerm_kubernetes_fleet_auto_upgrade_profile" "rapid" {
  name                        = "acctestfaup-%[2]d-rapid"
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
  channel                     = "Rapid"
  enabled                     = false
}
`, r.template(data), data.RandomInteger)
}

func (r KubernetesFleetAutoUpgradeProfileResource) listQuery() string {
	return `
list "azurerm_kubernetes_fleet_auto_upgrade_profile" "list" {
  provider         = azurerm
  include_resource = true
  config {
    kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
  }
}
`
}
