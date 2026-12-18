// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nat_gateway_public_ip_prefix_association_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/natgateways"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipprefixes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NatGatewayPublicIpPrefixAssociationResource struct{}

func TestAccNatGatewayPublicIpPrefixAssociation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}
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

func TestAccNatGatewayPublicIpPrefixAssociation_updateNatGateway(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}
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

func TestAccNatGatewayPublicIpPrefixAssociation_ipv6(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}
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

func TestAccNatGatewayPublicIpPrefixAssociation_multipleAssociations(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.multipleAssociations(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccNatGatewayPublicIpPrefixAssociation_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}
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

func TestAccNatGatewayPublicIpPrefixAssociation_deleted(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_nat_gateway_public_ip_prefix_association", "test")
	r := NatGatewayPublicIpPrefixAssociationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		// intentional as this is a Virtual Resource
		data.DisappearsStep(acceptance.DisappearsStepData{
			Config:       r.basic,
			TestResource: r,
		}),
	})
}

func (t NatGatewayPublicIpPrefixAssociationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseCompositeResourceID(state.ID, &natgateways.NatGatewayId{}, &publicipprefixes.PublicIPPrefixId{})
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
			for _, pip := range pointer.From(props.PublicIPPrefixes) {
				if strings.EqualFold(pointer.From(pip.Id), id.Second.ID()) {
					found = true
					break
				}
			}

			if !found {
				for _, pip := range pointer.From(props.PublicIPPrefixesV6) {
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

func (NatGatewayPublicIpPrefixAssociationResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseCompositeResourceID(state.ID, &natgateways.NatGatewayId{}, &publicipprefixes.PublicIPPrefixId{})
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

	updatedIPv4Prefixes := make([]natgateways.SubResource, 0)
	for _, publicIpPrefix := range pointer.From(resp.Model.Properties.PublicIPPrefixes) {
		if strings.EqualFold(pointer.From(publicIpPrefix.Id), id.Second.ID()) {
			continue
		}

		updatedIPv4Prefixes = append(updatedIPv4Prefixes, publicIpPrefix)
	}
	resp.Model.Properties.PublicIPPrefixes = pointer.To(updatedIPv4Prefixes)

	updatedIPv6Prefixes := make([]natgateways.SubResource, 0)
	for _, publicIpPrefix := range pointer.From(resp.Model.Properties.PublicIPPrefixesV6) {
		if strings.EqualFold(pointer.From(publicIpPrefix.Id), id.Second.ID()) {
			continue
		}

		updatedIPv6Prefixes = append(updatedIPv6Prefixes, publicIpPrefix)
	}
	resp.Model.Properties.PublicIPPrefixesV6 = pointer.To(updatedIPv6Prefixes)

	if err := networkclient.From(client).NatGateways.CreateOrUpdateThenPoll(ctx2, *id.First, *resp.Model); err != nil {
		return nil, fmt.Errorf("deleting %s: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (r NatGatewayPublicIpPrefixAssociationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Standard"
}

resource "azurerm_nat_gateway_public_ip_prefix_association" "test" {
  nat_gateway_id      = azurerm_nat_gateway.test.id
  public_ip_prefix_id = azurerm_public_ip_prefix.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r NatGatewayPublicIpPrefixAssociationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_nat_gateway_public_ip_prefix_association" "import" {
  nat_gateway_id      = azurerm_nat_gateway_public_ip_prefix_association.test.nat_gateway_id
  public_ip_prefix_id = azurerm_nat_gateway_public_ip_prefix_association.test.public_ip_prefix_id
}
`, r.basic(data))
}

func (r NatGatewayPublicIpPrefixAssociationResource) updateNatGateway(data acceptance.TestData) string {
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

resource "azurerm_nat_gateway_public_ip_prefix_association" "test" {
  nat_gateway_id      = azurerm_nat_gateway.test.id
  public_ip_prefix_id = azurerm_public_ip_prefix.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r NatGatewayPublicIpPrefixAssociationResource) ipv6(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "StandardV2"
}

resource "azurerm_nat_gateway_public_ip_prefix_association" "test" {
  nat_gateway_id      = azurerm_nat_gateway.test.id
  public_ip_prefix_id = azurerm_public_ip_prefix.test.id
}
`, r.templateIPv6(data, string(publicipprefixes.PublicIPPrefixSkuNameStandardVTwo)), data.RandomInteger)
}

func (r NatGatewayPublicIpPrefixAssociationResource) multipleAssociations(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_nat_gateway" "test" {
  name                = "acctest-NatGateway-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "StandardV2"
}

resource "azurerm_nat_gateway_public_ip_prefix_association" "test" {
  nat_gateway_id      = azurerm_nat_gateway.test.id
  public_ip_prefix_id = azurerm_public_ip_prefix.test.id
}

resource "azurerm_nat_gateway_public_ip_prefix_association" "test2" {
  nat_gateway_id      = azurerm_nat_gateway.test.id
  public_ip_prefix_id = azurerm_public_ip_prefix.test2.id
}
`, r.templateDualStack(data), data.RandomInteger)
}

func (NatGatewayPublicIpPrefixAssociationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-%d"
  location = "%s"
}

resource "azurerm_public_ip_prefix" "test" {
  name                = "acctestpublicIPPrefix-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  prefix_length       = 30
  zones               = ["1"]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (NatGatewayPublicIpPrefixAssociationResource) templateIPv6(data acceptance.TestData, sku string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-v6-%[1]d"
  location = "%[2]s"
}

resource "azurerm_public_ip_prefix" "test" {
  name                = "acctestpublicIPPrefixV6-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  ip_version          = "IPv6"
  prefix_length       = 127
  sku                 = "%[3]s"
}
`, data.RandomInteger, data.Locations.Primary, sku)
}

func (NatGatewayPublicIpPrefixAssociationResource) templateDualStack(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ngpi-dual-%[1]d"
  location = "%[2]s"
}

resource "azurerm_public_ip_prefix" "test" {
  name                = "acctestpublicIPPrefix-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  prefix_length       = 30
  sku                 = "StandardV2"
}

resource "azurerm_public_ip_prefix" "test2" {
  name                = "acctestpublicIPPrefixV6-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  ip_version          = "IPv6"
  prefix_length       = 127
  sku                 = "StandardV2"
}
`, data.RandomInteger, data.Locations.Primary)
}
