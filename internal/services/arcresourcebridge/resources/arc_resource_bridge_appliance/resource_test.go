// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package arc_resource_bridge_appliance_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resourceconnector/2022-10-27/appliances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	arcresourcebridgeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/arcresourcebridge/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ArcResourceBridgeApplianceResource struct{}

func TestAccArcResourceBridgeAppliance_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_arc_resource_bridge_appliance", "test")
	r := ArcResourceBridgeApplianceResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccArcResourceBridgeAppliance_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_arc_resource_bridge_appliance", "test")
	r := ArcResourceBridgeApplianceResource{}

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

func TestAccArcResourceBridgeAppliance_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_arc_resource_bridge_appliance", "test")
	r := ArcResourceBridgeApplianceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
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

func TestAccArcResourceBridgeAppliance_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_arc_resource_bridge_appliance", "test")
	r := ArcResourceBridgeApplianceResource{}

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

func TestAccArcResourceBridgeAppliance_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_arc_resource_bridge_appliance", "test")
	r := ArcResourceBridgeApplianceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_arc_resource_bridge_appliance"),
		},
	})
}

func (r ArcResourceBridgeApplianceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := appliances.ParseApplianceID(state.ID)
	if err != nil {
		return nil, err
	}

	client := arcresourcebridgeclient.From(clients).AppliancesClient
	resp, err := client.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %q: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r ArcResourceBridgeApplianceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

resource "azurerm_arc_resource_bridge_appliance" "test" {
  name                    = "acctestrcapplicance-%[2]d"
  location                = azurerm_resource_group.test.location
  resource_group_name     = azurerm_resource_group.test.name
  distro                  = "AKSEdge"
  infrastructure_provider = "VMWare"
  identity {
    type = "SystemAssigned"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r ArcResourceBridgeApplianceResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

resource "azurerm_arc_resource_bridge_appliance" "test" {
  name                    = "acctestrcapplicance-%[2]d"
  location                = azurerm_resource_group.test.location
  resource_group_name     = azurerm_resource_group.test.name
  distro                  = "AKSEdge"
  infrastructure_provider = "VMWare"
  identity {
    type = "SystemAssigned"
  }
  tags = {
    "hello" = "world"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r ArcResourceBridgeApplianceResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

resource "azurerm_arc_resource_bridge_appliance" "test" {
  name                    = "acctestrcapplicance-%[2]d"
  location                = azurerm_resource_group.test.location
  resource_group_name     = azurerm_resource_group.test.name
  distro                  = "AKSEdge"
  infrastructure_provider = "VMWare"
  public_key_base64       = "%[3]s"
  identity {
    type = "SystemAssigned"
  }
  tags = {
    "hello" = "world"
  }
}
`, r.template(data), data.RandomInteger, r.generatePublicKey())
}

func (r ArcResourceBridgeApplianceResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s
resource "azurerm_arc_resource_bridge_appliance" "import" {
  name                    = azurerm_arc_resource_bridge_appliance.test.name
  location                = azurerm_arc_resource_bridge_appliance.test.location
  resource_group_name     = azurerm_arc_resource_bridge_appliance.test.resource_group_name
  distro                  = azurerm_arc_resource_bridge_appliance.test.distro
  infrastructure_provider = azurerm_arc_resource_bridge_appliance.test.infrastructure_provider
  identity {
    type = "SystemAssigned"
  }
}
`, r.basic(data), data.RandomInteger)
}

func (r ArcResourceBridgeApplianceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestrg-appliances-%[1]d"
  location = "%[2]s"
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r ArcResourceBridgeApplianceResource) generatePublicKey() string {
	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PublicKey(&privateKey.PublicKey))
}
