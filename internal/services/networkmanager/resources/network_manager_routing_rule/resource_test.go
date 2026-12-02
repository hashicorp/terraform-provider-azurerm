// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_routing_rule_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/routingrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkManagerRoutingRuleResource struct{}

func TestAccNetworkManagerRoutingRule_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_routing_rule", "test")
	r := NetworkManagerRoutingRuleResource{}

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

func TestAccNetworkManagerRoutingRule_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_routing_rule", "test")
	r := NetworkManagerRoutingRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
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

func TestAccNetworkManagerRoutingRule_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_routing_rule", "test")
	r := NetworkManagerRoutingRuleResource{}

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

func TestAccNetworkManagerRoutingRule_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_routing_rule", "test")
	r := NetworkManagerRoutingRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkManagerRoutingRule_nextHopAddressKnownAfterApply(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_manager_routing_rule", "test")
	r := NetworkManagerRoutingRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.nextHopAddressKnownAfterApply(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r NetworkManagerRoutingRuleResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := routingrules.ParseRuleID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := networkclient.From(client).RoutingRules.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r NetworkManagerRoutingRuleResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_routing_rule" "test" {
  name               = "acctest-nmrr-%[2]d"
  rule_collection_id = azurerm_network_manager_routing_rule_collection.test.id
  destination {
    type    = "AddressPrefix"
    address = "10.0.0.0/24"
  }

  next_hop {
    type = "VirtualNetworkGateway"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerRoutingRuleResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_manager_routing_rule" "import" {
  name               = azurerm_network_manager_routing_rule.test.name
  rule_collection_id = azurerm_network_manager_routing_rule_collection.test.id
  destination {
    type    = azurerm_network_manager_routing_rule.test.destination[0].type
    address = azurerm_network_manager_routing_rule.test.destination[0].address
  }

  next_hop {
    type = azurerm_network_manager_routing_rule.test.next_hop[0].type
  }
}
`, r.basic(data))
}

func (r NetworkManagerRoutingRuleResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_routing_rule" "test" {
  name               = "acctest-nmrr-%[2]d"
  rule_collection_id = azurerm_network_manager_routing_rule_collection.test.id
  description        = "This is a test Routing Rule"
  destination {
    type    = "ServiceTag"
    address = "ActionGroup"
  }

  next_hop {
    type    = "VirtualAppliance"
    address = "10.0.10.1"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerRoutingRuleResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_network_manager_routing_rule" "test" {
  name               = "acctest-nmrr-%[2]d"
  rule_collection_id = azurerm_network_manager_routing_rule_collection.test.id
  description        = "This is an updated test Routing Rule"
  destination {
    type    = "ServiceTag"
    address = "AppServiceManagement"
  }

  next_hop {
    type    = "VirtualAppliance"
    address = "10.0.20.2"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerRoutingRuleResource) nextHopAddressKnownAfterApply(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  address_space       = ["10.0.0.0/16"]
}

resource "azurerm_subnet" "test" {
  name                 = "internal"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/24"]
}

resource "azurerm_network_interface" "test" {
  name                = "acctest-nic-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}

resource "azurerm_network_manager_routing_rule" "test" {
  name               = "acctest-nmrr-%[2]d"
  rule_collection_id = azurerm_network_manager_routing_rule_collection.test.id
  destination {
    type    = "AddressPrefix"
    address = "10.0.0.0/24"
  }

  next_hop {
    type    = "VirtualAppliance"
    address = azurerm_network_interface.test.private_ip_address
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkManagerRoutingRuleResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-network-manager-rr-%d"
  location = "%s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_network_manager" "test" {
  name                = "acctest-nm-rc-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  scope {
    subscription_ids = [data.azurerm_subscription.current.id]
  }
  scope_accesses = ["Routing"]
}

resource "azurerm_network_manager_network_group" "test" {
  name               = "acctest-nmng-%[1]d"
  network_manager_id = azurerm_network_manager.test.id
}

resource "azurerm_network_manager_routing_configuration" "test" {
  name               = "acctest-nmrc-%[1]d"
  network_manager_id = azurerm_network_manager.test.id
}

resource "azurerm_network_manager_routing_rule_collection" "test" {
  name                     = "acctest-nmrrc-%[1]d"
  routing_configuration_id = azurerm_network_manager_routing_configuration.test.id
  network_group_ids        = [azurerm_network_manager_network_group.test.id]
  description              = "test routing rule collection"
}
`, data.RandomInteger, data.Locations.Primary)
}
