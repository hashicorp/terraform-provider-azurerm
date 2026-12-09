// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nat_gateway_public_ip_association_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/natgateways"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipaddresses"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NatGatewayPublicIpAssociationResource struct{}

func TestAccNatGatewayPublicIpAssociation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		// intentional as this is a Virtual Resource
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNatGatewayPublicIpAssociation_updateNatGateway(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		// intentional as this is a Virtual Resource
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.updateNatGateway(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNatGatewayPublicIpAssociation_ipv6(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.ipv6(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNatGatewayPublicIpAssociation_multipleAssociations(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.multipleAssociations(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That("azurerm_nat_gateway_public_ip_association.test.0").ExistsInAzure(r),
				check.That("azurerm_nat_gateway_public_ip_association.test.1").ExistsInAzure(r),
				check.That("azurerm_nat_gateway_public_ip_association.test.2").ExistsInAzure(r),
			),
		},
		data.ImportStepFor("azurerm_nat_gateway_public_ip_association.test.0"),
		data.ImportStepFor("azurerm_nat_gateway_public_ip_association.test.1"),
		data.ImportStepFor("azurerm_nat_gateway_public_ip_association.test.2"),
	})
}

func TestAccNatGatewayPublicIpAssociation_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		// intentional as this is a Virtual Resource
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccNatGatewayPublicIpAssociation_deleted(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_association", "test")
	r := NatGatewayPublicIpAssociationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		// intentional as this is a Virtual Resource
		data.DisappearsStep(acceptance.DisappearsStepData{
			Config:       r.basic,
			TestResource: r,
		}),
	})
}

func (t NatGatewayPublicIpAssociationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseCompositeResourceID(state.ID, &natgateways.NatGatewayId{}, &commonids.PublicIPAddressId{})
	if err != nil {
		return nil, err
	}

	resp, err := networkclient.From(clients).NatGateways.Get(ctx, *id.First, natgateways.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id.First, err)
	}

	found := false
	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			for _, pip := range pointer.From(props.PublicIPAddresses) {
				if strings.EqualFold(pointer.From(pip.Id), id.Second.ID()) {
					found = true
					break
				}
			}

			if !found {
				for _, pip := range pointer.From(props.PublicIPAddressesV6) {
					if strings.EqualFold(pointer.From(pip.Id), id.Second.ID()) {
						found = true
						break
					}
				}
			}
		}
	}

	return pointer.To(found), nil
}

func (NatGatewayPublicIpAssociationResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseCompositeResourceID(state.ID, &natgateways.NatGatewayId{}, &commonids.PublicIPAddressId{})
	if err != nil {
		return nil, err
	}

	ctx2, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	resp, err := networkclient.From(client).NatGateways.Get(ctx2, *id.First, natgateways.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id.First, err)
	}

	if resp.Model == nil {
		return nil, fmt.Errorf("retrieving %s: `model` was nil", id.First)
	}
	if resp.Model.Properties == nil {
		return nil, fmt.Errorf("retrieving %s: `properties` was nil", id.First)
	}

	updatedIPv4Addresses := make([]natgateways.SubResource, 0)
	for _, publicIpAddress := range pointer.From(resp.Model.Properties.PublicIPAddresses) {
		if strings.EqualFold(pointer.From(publicIpAddress.Id), id.Second.ID()) {
			continue
		}

		updatedIPv4Addresses = append(updatedIPv4Addresses, publicIpAddress)
	}
	resp.Model.Properties.PublicIPAddresses = pointer.To(updatedIPv4Addresses)

	updatedIPv6Addresses := make([]natgateways.SubResource, 0)
	for _, publicIpAddress := range pointer.From(resp.Model.Properties.PublicIPAddressesV6) {
		if strings.EqualFold(pointer.From(publicIpAddress.Id), id.Second.ID()) {
			continue
		}

		updatedIPv6Addresses = append(updatedIPv6Addresses, publicIpAddress)
	}
	resp.Model.Properties.PublicIPAddressesV6 = pointer.To(updatedIPv6Addresses)

	if err := networkclient.From(client).NatGateways.CreateOrUpdateThenPoll(ctx2, *id.First, *resp.Model); err != nil {
		return nil, fmt.Errorf("deleting %s: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (r NatGatewayPublicIpAssociationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Standard"
}

resource "azurerm_nat_gateway_public_ip_association" "test" {
  nat_gateway_id       = azurerm_nat_gateway.test.id
  public_ip_address_id = azurerm_public_ip.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r NatGatewayPublicIpAssociationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_nat_gateway_public_ip_association" "import" {
  nat_gateway_id       = azurerm_nat_gateway_public_ip_association.test.nat_gateway_id
  public_ip_address_id = azurerm_nat_gateway_public_ip_association.test.public_ip_address_id
}
`, r.basic(data))
}

func (r NatGatewayPublicIpAssociationResource) ipv6(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "StandardV2"
}

resource "azurerm_nat_gateway_public_ip_association" "test" {
  nat_gateway_id       = azurerm_nat_gateway.test.id
  public_ip_address_id = azurerm_public_ip.test.id
}
`, r.templateIPv6(data, string(publicipaddresses.PublicIPAddressSkuNameStandardVTwo)), data.RandomInteger)
}

func (r NatGatewayPublicIpAssociationResource) multipleAssociations(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "StandardV2"
}

resource "azurerm_nat_gateway_public_ip_association" "test" {
  count = 3

  nat_gateway_id       = azurerm_nat_gateway.test.id
  public_ip_address_id = [azurerm_public_ip.test.id, azurerm_public_ip.test2.id, azurerm_public_ip.test3.id][count.index]
}
`, r.templateDualStack(data), data.RandomInteger)
}

func (r NatGatewayPublicIpAssociationResource) updateNatGateway(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Standard"
  tags = {
    Hello = "World"
  }
}

resource "azurerm_nat_gateway_public_ip_association" "test" {
  nat_gateway_id       = azurerm_nat_gateway.test.id
  public_ip_address_id = azurerm_public_ip.test.id
}
`, r.template(data), data.RandomInteger)
}

func (NatGatewayPublicIpAssociationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-%[1]d"
  location = "%[2]s"
}

resource "azurerm_public_ip" "test" {
  name                = "acctest-PIP-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "Standard"
}
`, data.RandomInteger, data.Locations.Primary)
}

func (NatGatewayPublicIpAssociationResource) templateIPv6(data acceptance.TestData, sku string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-v6-%[1]d"
  location = "%[2]s"
}

resource "azurerm_public_ip" "test" {
  name                = "acctest-PIPv6-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "%[3]s"
  ip_version          = "IPv6"
}
`, data.RandomInteger, data.Locations.Primary, sku)
}

func (NatGatewayPublicIpAssociationResource) templateDualStack(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-dual-%[1]d"
  location = "%[2]s"
}

resource "azurerm_public_ip" "test" {
  name                = "acctest-PIPv4-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "StandardV2"
}

resource "azurerm_public_ip" "test2" {
  name                = "acctest-PIPv6-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "StandardV2"
  ip_version          = "IPv6"
}

resource "azurerm_public_ip" "test3" {
  name                = "acctest-PIPv6b-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "StandardV2"
  ip_version          = "IPv6"
}
`, data.RandomInteger, data.Locations.Primary)
}
