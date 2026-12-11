// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/ipampools"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkManagerIpamPoolResource struct{}

func testAccNetworkManagerIpamPool_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccNetworkManagerIpamPool_basicIPv6(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicIpv6(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccNetworkManagerIpamPool_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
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

func testAccNetworkManagerIpamPool_updateAddressPrefixes(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.addressPrefixesWithVirtualNetwork(data, `["10.0.0.0/24"]`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.addressPrefixesWithVirtualNetwork(data, `["10.0.0.0/24", "10.1.0.0/24"]`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.addressPrefixesWithVirtualNetwork(data, `["10.0.0.0/24"]`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.addressPrefixes(data, `["10.2.0.0/24"]`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.addressPrefixesFromUnknownValue(data, "10.3.0.0/24"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccNetworkManagerIpamPool_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func testAccNetworkManagerIpamPool_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_ipam_pool", "test")
	r := NetworkManagerIpamPoolResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r NetworkManagerIpamPoolResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := ipampools.ParseIPamPoolID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := networkclient.From(client).IPamPools.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r NetworkManagerIpamPoolResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = ["10.0.0.0/27"]
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerIpamPoolResource) basicIpv6(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = ["2001:db8::/46"]
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerIpamPoolResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_ipam_pool" "import" {
  name               = azurerm_network_manager_ipam_pool.test.name
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = azurerm_network_manager_ipam_pool.test.address_prefixes
}
`, r.basic(data))
}

func (r NetworkManagerIpamPoolResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  display_name       = "ipampool2"
  address_prefixes   = ["10.0.0.0/27"]
  description        = "This is another test IPAM pool"

  tags = {
    foo = "bar"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerIpamPoolResource) addressPrefixes(data acceptance.TestData, addressPrefixes string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = %[3]s
}
`, r.template(data), data.RandomInteger, addressPrefixes)
}

func (r NetworkManagerIpamPoolResource) addressPrefixesWithVirtualNetwork(data acceptance.TestData, addressPrefixes string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_virtual_network" "test" {
  name                = "acctestvirtnet%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_address_pool {
    id                     = azurerm_network_manager_ipam_pool.test.id
    number_of_ip_addresses = "16"
  }
}

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = %[3]s
}
`, r.template(data), data.RandomInteger, addressPrefixes)
}

func (r NetworkManagerIpamPoolResource) addressPrefixesFromUnknownValue(data acceptance.TestData, addressPrefix string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "terraform_data" "test" {
  input = "%[3]s"
}

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  address_prefixes   = [terraform_data.test.output]
}
`, r.template(data), data.RandomInteger, addressPrefix)
}

func (r NetworkManagerIpamPoolResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_ipam_pool" "parent" {
  name               = "acctest-ipampool-p-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  display_name       = "ipampool0"
  address_prefixes   = ["10.0.0.0/26", "10.0.1.0/27"]
}

resource "azurerm_network_manager_ipam_pool" "test" {
  name               = "acctest-ipampool-%[2]d"
  network_manager_id = azurerm_network_manager.test.id
  location           = azurerm_resource_group.test.location
  display_name       = "ipampool1"
  parent_pool_name   = azurerm_network_manager_ipam_pool.parent.name
  address_prefixes   = ["10.0.0.0/27", "10.0.1.0/28"]
  description        = "This is a test IPAM pool"

  tags = {
    foo = "bar"
    env = "test"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerIpamPoolResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-network-manager-ipampool-%d"
  location = "%s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_network_manager" "test" {
  name                = "acctest-nm-ipam-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  scope {
    subscription_ids = [data.azurerm_subscription.current.id]
  }
  scope_accesses = ["Connectivity"]
}
`, data.RandomInteger, data.Locations.Primary)
}
