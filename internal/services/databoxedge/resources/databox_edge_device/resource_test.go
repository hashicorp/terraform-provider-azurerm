// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package databox_edge_device_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/databoxedge/2022-03-01/devices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	databoxedgeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/databoxedge/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataboxEdgeDeviceResource struct{}

func TestAccDataboxEdgeDevice_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_databox_edge_device", "test")
	r := DataboxEdgeDeviceResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccDataboxEdgeDevice_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_databox_edge_device", "test")
	r := DataboxEdgeDeviceResource{}

	data.ResourceTest(
		t, r, []acceptance.TestStep{
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep(),
		},
	)
}

func TestAccDataboxEdgeDevice_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_databox_edge_device", "test")
	r := DataboxEdgeDeviceResource{}

	data.ResourceTest(
		t, r, []acceptance.TestStep{
			{
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			{
				Config:      r.requiresImport(data),
				ExpectError: acceptance.RequiresImportError("azurerm_databox_edge_device"),
			},
		},
	)
}

func TestAccDataboxEdgeDevice_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_databox_edge_device", "test")
	r := DataboxEdgeDeviceResource{}

	data.ResourceTest(
		t, r, []acceptance.TestStep{
			{
				Config: r.complete(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep(),
		},
	)
}

func TestAccDataboxEdgeDevice_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_databox_edge_device", "test")
	r := DataboxEdgeDeviceResource{}

	data.ResourceTest(
		t, r, []acceptance.TestStep{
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
				Config: r.basic(data),
				Check: acceptance.ComposeTestCheckFunc(
					check.That(data.ResourceName).ExistsInAzure(r),
				),
			},
			data.ImportStep(),
		},
	)
}

func (DataboxEdgeDeviceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := devices.ParseDataBoxEdgeDeviceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := databoxedgeclient.From(clients).DeviceClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

// Location has to be hard coded due to limited support of locations for this resource
func (DataboxEdgeDeviceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-databoxedge-%d"
  location = "%s"
}
`, data.RandomInteger, "eastus")
}

func (r DataboxEdgeDeviceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_databox_edge_device" "test" {
  name                = "acctest-dd-%s"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  sku_name = "EdgeP_Base-Standard"
}
`, r.template(data), data.RandomString)
}

func (r DataboxEdgeDeviceResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_databox_edge_device" "import" {
  name                = azurerm_databox_edge_device.test.name
  resource_group_name = azurerm_databox_edge_device.test.resource_group_name
  location            = azurerm_databox_edge_device.test.location

  sku_name = "EdgeP_Base-Standard"
}
`, r.basic(data))
}

func (r DataboxEdgeDeviceResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_databox_edge_device" "test" {
  name                = "acctest-dd-%s"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  sku_name = "EdgeP_Base-Standard"

  tags = {
    ENV = "Test"
  }
}
`, r.template(data), data.RandomString)
}
