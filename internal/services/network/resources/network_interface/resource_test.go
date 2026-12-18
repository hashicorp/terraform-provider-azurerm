// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_interface_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkinterfaces"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkInterfaceResource struct{}

func TestAccNetworkInterface_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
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

func TestAccNetworkInterface_disappears(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		data.DisappearsStep(acceptance.DisappearsStepData{
			Config:       r.basic,
			TestResource: r,
		}),
	})
}

func TestAccNetworkInterface_auxiliary(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.auxiliaryNone(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.auxiliaryAcceleratedConnections(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.auxiliaryNone(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_dnsServers(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dnsServers(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.dnsServersUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.dnsServersRemoved(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_edgeZone(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.edgeZone(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_enableAcceleratedNetworking(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// Enabled
			Config: r.enableAcceleratedNetworking(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			// Disabled
			Config: r.enableAcceleratedNetworking(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			// Enabled
			Config: r.enableAcceleratedNetworking(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_enableIPForwarding(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// Enabled
			Config: r.enableIPForwarding(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			// Disabled
			Config: r.enableIPForwarding(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			// Enabled
			Config: r.enableIPForwarding(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_internalDomainNameLabel(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.internalDomainNameLabel(data, "1"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.internalDomainNameLabel(data, "2"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_ipv6(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.ipv6(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("ip_configuration.0.private_ip_address_version").HasValue("IPv4"),
				check.That(data.ResourceName).Key("ip_configuration.1.private_ip_address_version").HasValue("IPv6"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_multipleIPConfigurations(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.multipleIPConfigurations(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_publicIP(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.publicIP(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.publicIPRemoved(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.publicIP(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_network_interface"),
		},
	})
}

func TestAccNetworkInterface_static(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.static(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_staticIPUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.staticIPUpdate(data, "10.0.2.15"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.single", "records.*", "10.0.2.15"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.multiple", "records.*", "10.0.2.15"),
			),
		},
		data.ImportStep(),
		{
			Config: r.staticIPUpdate(data, "10.0.2.16"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.single", "records.*", "10.0.2.16"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.multiple", "records.*", "10.0.2.16"),
			),
		},
		data.ImportStep(),
		{
			Config: r.staticIPUpdate(data, "10.0.2.15"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.single", "records.*", "10.0.2.15"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.multiple", "records.*", "10.0.2.15"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_primaryIPUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.primaryIPUpdate(data, "second", "10.0.2.16", "first", "10.0.2.15"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("private_ip_address").HasValue("10.0.2.16"),
				check.That("data.azurerm_network_interface.test").Key("private_ip_address").HasValue("10.0.2.16"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.test", "records.*", "10.0.2.16"),
			),
		},
		data.ImportStep(),
		{
			Config: r.primaryIPUpdate(data, "second", "10.0.2.17", "first", "10.0.2.15"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("private_ip_address").HasValue("10.0.2.17"),
				check.That("data.azurerm_network_interface.test").Key("private_ip_address").HasValue("10.0.2.17"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.test", "records.*", "10.0.2.17"),
			),
		},
		data.ImportStep(),
		{
			Config: r.primaryIPUpdate(data, "first", "10.0.2.15", "second", "10.0.2.17"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("private_ip_address").HasValue("10.0.2.15"),
				check.That("data.azurerm_network_interface.test").Key("private_ip_address").HasValue("10.0.2.15"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.test", "records.*", "10.0.2.15"),
			),
		},
		data.ImportStep(),
		{
			Config: r.primaryIPUpdate(data, "second", "10.0.2.16", "first", "10.0.2.15"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("private_ip_address").HasValue("10.0.2.16"),
				check.That("data.azurerm_network_interface.test").Key("private_ip_address").HasValue("10.0.2.16"),
				resource.TestCheckTypeSetElemAttr("azurerm_dns_a_record.test", "records.*", "10.0.2.16"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_tags(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.tags(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.tagsUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.multipleIPConfigurations(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_updateMultipleParameters(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withMultipleParameters(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.updateMultipleParameters(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_pointToGatewayLB(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.pointToGatewayLB(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNetworkInterface_tagsOfNicAttachedToPrivateEndpointCanBeUpdated(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_interface", "test")
	r := NetworkInterfaceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - sets up what the resource needs, before the resource itself
			Config: r.privateEndpoint(data, false),
		},
		{
			Config: r.privateEndpointNic(data, ""),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.privateEndpointNic(data, `
  tags = {
   someTagKey = "someTagValue"
  }`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r NetworkInterfaceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseNetworkInterfaceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := networkclient.From(clients).NetworkInterfaces.Get(ctx, *id, networkinterfaces.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (NetworkInterfaceResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseNetworkInterfaceID(state.ID)
	if err != nil {
		return nil, err
	}

	if err = networkclient.From(client).NetworkInterfaces.DeleteThenPoll(ctx, *id); err != nil {
		return nil, fmt.Errorf("deleting %s: %+v", *id, err)
	}

	return pointer.To(true), nil
}

func (r NetworkInterfaceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) auxiliaryNone(data acceptance.TestData) string {
	// Auxiliary Mode Nic is enabled in specific regions (https://learn.microsoft.com/azure/networking/nva-accelerated-connections#supported-regions) for now
	// To not affect other testcases of `Network`, hard-code to that for now
	data.Locations.Primary = "westus"

	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                           = "acctestni-%d"
  location                       = "%s"
  resource_group_name            = azurerm_resource_group.test.name
  accelerated_networking_enabled = true

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    fastpathenabled = "true"
  }
}
`, r.template(data), data.RandomInteger, data.Locations.Primary)
}

func (r NetworkInterfaceResource) auxiliaryAcceleratedConnections(data acceptance.TestData) string {
	// Auxiliary Mode Nic is enabled in specific regions (https://learn.microsoft.com/azure/networking/nva-accelerated-connections#supported-regions) for now
	// To not affect other testcases of `Network`, hard-code to that for now
	data.Locations.Primary = "westus"

	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                           = "acctestni-%d"
  location                       = "%s"
  resource_group_name            = azurerm_resource_group.test.name
  auxiliary_mode                 = "AcceleratedConnections"
  auxiliary_sku                  = "A2"
  accelerated_networking_enabled = true

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    fastpathenabled = "true"
  }
}
`, r.template(data), data.RandomInteger, data.Locations.Primary)
}

func (r NetworkInterfaceResource) withMultipleParameters(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                           = "acctestni-%d"
  location                       = azurerm_resource_group.test.location
  resource_group_name            = azurerm_resource_group.test.name
  ip_forwarding_enabled          = true
  accelerated_networking_enabled = true
  internal_dns_name_label        = "acctestni-%s"

  dns_servers = [
    "10.0.0.5",
    "10.0.0.6"
  ]

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    env = "Test"
  }
}
`, r.template(data), data.RandomInteger, data.RandomString)
}

func (r NetworkInterfaceResource) updateMultipleParameters(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                           = "acctestni-%d"
  location                       = azurerm_resource_group.test.location
  resource_group_name            = azurerm_resource_group.test.name
  ip_forwarding_enabled          = false
  accelerated_networking_enabled = false
  internal_dns_name_label        = "acctestni-%s"

  dns_servers = [
    "10.0.0.5",
    "10.0.0.7"
  ]

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    env = "Test2"
  }
}
`, r.template(data), data.RandomInteger, data.RandomString)
}

func (r NetworkInterfaceResource) dnsServers(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  dns_servers = [
    "10.0.0.5",
    "10.0.0.6"
  ]

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) dnsServersUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  dns_servers = [
    "10.0.0.6",
    "10.0.0.5"
  ]

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) dnsServersRemoved(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) edgeZone(data acceptance.TestData) string {
	// @tombuildsstuff: WestUS has an edge zone available - so hard-code to that for now
	data.Locations.Primary = "westus"

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[2]d"
  location = "%[1]s"
}

data "azurerm_extended_locations" "test" {
  location = azurerm_resource_group.test.location
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvn-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  edge_zone           = data.azurerm_extended_locations.test.extended_locations[0]
  address_space       = ["10.0.0.0/16"]
}

resource "azurerm_subnet" "test" {
  name                            = "internal"
  resource_group_name             = azurerm_resource_group.test.name
  virtual_network_name            = azurerm_virtual_network.test.name
  address_prefixes                = ["10.0.2.0/24"]
  default_outbound_access_enabled = false
}

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  edge_zone           = data.azurerm_extended_locations.test.extended_locations[0]

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, data.Locations.Primary, data.RandomInteger)
}

func (r NetworkInterfaceResource) enableAcceleratedNetworking(data acceptance.TestData, enabled bool) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                           = "acctestni-%d"
  location                       = azurerm_resource_group.test.location
  resource_group_name            = azurerm_resource_group.test.name
  accelerated_networking_enabled = %t

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger, enabled)
}

func (r NetworkInterfaceResource) enableIPForwarding(data acceptance.TestData, enabled bool) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                  = "acctestni-%d"
  location              = azurerm_resource_group.test.location
  resource_group_name   = azurerm_resource_group.test.name
  ip_forwarding_enabled = %t

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger, enabled)
}

func (r NetworkInterfaceResource) internalDomainNameLabel(data acceptance.TestData, suffix string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                    = "acctestni-%d"
  location                = azurerm_resource_group.test.location
  resource_group_name     = azurerm_resource_group.test.name
  internal_dns_name_label = "acctestni-%s-%s"

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger, suffix, data.RandomString)
}

func (r NetworkInterfaceResource) ipv6(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
    primary                       = true
  }

  ip_configuration {
    name                          = "secondary"
    private_ip_address_allocation = "Dynamic"
    private_ip_address_version    = "IPv6"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) multipleIPConfigurations(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
    primary                       = true
  }

  ip_configuration {
    name                          = "secondary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) publicIP(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
    public_ip_address_id          = azurerm_public_ip.test.id
  }
}
`, r.publicIPTemplate(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) publicIPRemoved(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.publicIPTemplate(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) publicIPTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_public_ip" "test" {
  name                = "acctestpublicip-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "import" {
  name                = azurerm_network_interface.test.name
  location            = azurerm_network_interface.test.location
  resource_group_name = azurerm_network_interface.test.resource_group_name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}
`, r.basic(data))
}

func (r NetworkInterfaceResource) static(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "10.0.2.15"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) staticIPUpdate(data acceptance.TestData, address string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_dns_zone" "test" {
  name                = "acctest-%d.example.com"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_dns_a_record" "single" {
  name                = "single"
  zone_name           = azurerm_dns_zone.test.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300
  records             = [azurerm_network_interface.test.private_ip_address]
}

resource "azurerm_dns_a_record" "multiple" {
  name                = "multiple"
  zone_name           = azurerm_dns_zone.test.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300
  records             = azurerm_network_interface.test.private_ip_addresses
}

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "%s"
  }
}
`, r.template(data), data.RandomInteger, data.RandomInteger, address)
}

func (r NetworkInterfaceResource) primaryIPUpdate(data acceptance.TestData, primaryName, primaryAddress, secondaryName, secondaryAddress string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_dns_zone" "test" {
  name                = "acctest-%d.example.com"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_dns_a_record" "test" {
  name                = "primary"
  zone_name           = azurerm_dns_zone.test.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300
  records             = [azurerm_network_interface.test.private_ip_address]
}

data "azurerm_network_interface" "test" {
  name                = azurerm_network_interface.test.name
  resource_group_name = azurerm_network_interface.test.resource_group_name
  depends_on          = [azurerm_network_interface.test]
}

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "%s"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "%s"
    primary                       = true
  }

  ip_configuration {
    name                          = "%s"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "%s"
    primary                       = false
  }
}
`, r.template(data), data.RandomInteger, data.RandomInteger, primaryName, primaryAddress, secondaryName, secondaryAddress)
}

func (r NetworkInterfaceResource) tags(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    Hello = "World"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) tagsUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_interface" "test" {
  name                = "acctestni-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "primary"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }

  tags = {
    Hello     = "World"
    Elephants = "Five"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) pointToGatewayLB(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_virtual_network" "gateway" {
  name                = "acctestvnet-gw-%[2]d"
  address_space       = ["11.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "gateway" {
  name                 = "acctestsubnet-gw-%[2]d"
  resource_group_name  = azurerm_virtual_network.gateway.resource_group_name
  virtual_network_name = azurerm_virtual_network.gateway.name
  address_prefixes     = ["11.0.2.0/24"]
}

resource "azurerm_lb" "gateway" {
  name                = "acctestlb-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Gateway"

  frontend_ip_configuration {
    name      = "feip"
    subnet_id = azurerm_subnet.gateway.id
  }
}

resource "azurerm_lb_backend_address_pool" "gateway" {
  name            = "acctestbap-%[2]d"
  loadbalancer_id = azurerm_lb.gateway.id
  tunnel_interface {
    identifier = 900
    type       = "Internal"
    protocol   = "VXLAN"
    port       = 15000
  }
}

resource "azurerm_public_ip" "test" {
  name                = "acctestpip-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  allocation_method   = "Static"
}

resource "azurerm_network_interface" "test" {
  name                = "acctestnic-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                                               = "gateway"
    public_ip_address_id                               = azurerm_public_ip.test.id
    gateway_load_balancer_frontend_ip_configuration_id = azurerm_lb.gateway.frontend_ip_configuration.0.id
    private_ip_address_allocation                      = "Dynamic"
    subnet_id                                          = azurerm_subnet.test.id
  }
}
`, r.template(data), data.RandomInteger)
}

func (r NetworkInterfaceResource) privateEndpoint(data acceptance.TestData, peDependsOnNic bool) string {
	peDependsOn := ""
	if peDependsOnNic {
		// Needed once NIC is imported, so Terraform destroy the private endpoint first
		peDependsOn = "depends_on = [ azurerm_network_interface.test ]"
	}

	return fmt.Sprintf(`
%[1]s

resource "azurerm_storage_account" "test" {
  name                     = "sa%[2]d"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_private_endpoint" "test" {
  name                = "acctestpe-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  subnet_id                     = azurerm_subnet.test.id
  custom_network_interface_name = "acctestnic-%[2]d"

  private_service_connection {
    name                           = "acctestpsc-%[2]d"
    private_connection_resource_id = azurerm_storage_account.test.id
    is_manual_connection           = false
    subresource_names              = ["blob"]
  }

  %[3]s
}

`, r.template(data), data.RandomInteger, peDependsOn)
}

func (r NetworkInterfaceResource) privateEndpointNic(data acceptance.TestData, tags string) string {
	return fmt.Sprintf(`
%[1]s

import {
  id = "/subscriptions/%[2]s/resourceGroups/acctestRG-%[3]d/providers/Microsoft.Network/networkInterfaces/acctestnic-%[3]d"
  to = azurerm_network_interface.test
}
resource "azurerm_network_interface" "test" {
  accelerated_networking_enabled = false
  ip_forwarding_enabled          = false
  location                       = azurerm_resource_group.test.location
  name                           = "acctestnic-%[3]d"
  resource_group_name            = azurerm_resource_group.test.name
  ip_configuration {
    name                          = "test"
    primary                       = true
    private_ip_address            = "10.0.2.4"
    private_ip_address_allocation = "Dynamic"
    private_ip_address_version    = "IPv4"
    subnet_id                     = azurerm_subnet.test.id
  }
  lifecycle {
    # The real ip_configuration.name is difficult to get, opt-out instead since we only care about tags update
    ignore_changes = [ip_configuration]
  }
%[4]s
}
`, r.privateEndpoint(data, true), data.Client().SubscriptionID, data.RandomInteger, tags)
}

func (NetworkInterfaceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvn-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  address_space       = ["10.0.0.0/16"]

}

resource "azurerm_subnet" "test" {
  name                 = "internal"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/24"]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
