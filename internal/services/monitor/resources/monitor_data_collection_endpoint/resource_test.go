// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_data_collection_endpoint_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/insights/2023-03-11/datacollectionendpoints"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MonitorDataCollectionEndpointResource struct{}

func (r MonitorDataCollectionEndpointResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := datacollectionendpoints.ParseDataCollectionEndpointID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := monitorclient.From(client).DataCollectionEndpointsClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}
	return pointer.To(true), nil
}

func TestAccMonitorDataCollectionEndpoint_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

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

func TestAccMonitorDataCollectionEndpoint_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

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

func TestAccMonitorDataCollectionEndpoint_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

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
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorDataCollectionEndpoint_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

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

func TestAccMonitorDataCollectionEndpoint_completePreflightPlan(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:             r.completePreflightPlan(data),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
	})
}

func TestAccMonitorDataCollectionEndpoint_preflightRejected(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_data_collection_endpoint", "test")
	r := MonitorDataCollectionEndpointResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.preflightRejected(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`location 'notaregion' is not available for resource type`),
		},
	})
}

func (r MonitorDataCollectionEndpointResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s
resource "azurerm_monitor_data_collection_endpoint" "test" {
  name                = "acctestmdce-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorDataCollectionEndpointResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s
resource "azurerm_monitor_data_collection_endpoint" "test" {
  name                          = "acctestmdce-%[2]d"
  resource_group_name           = azurerm_resource_group.test.name
  location                      = azurerm_resource_group.test.location
  kind                          = "Windows"
  public_network_access_enabled = false
  description                   = "acc test monitor_data_collection_endpoint complete"
  tags = {
    ENV = "test"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorDataCollectionEndpointResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s
resource "azurerm_monitor_data_collection_endpoint" "import" {
  name                = azurerm_monitor_data_collection_endpoint.test.name
  resource_group_name = azurerm_monitor_data_collection_endpoint.test.resource_group_name
  location            = azurerm_monitor_data_collection_endpoint.test.location
}
`, r.basic(data))
}

func (r MonitorDataCollectionEndpointResource) completePreflightPlan(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    enhanced_validation {
      preflight_enabled = true
    }
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-DataCollectionEndpoint-%[1]d"
  location = "%[2]s"
}

resource "azurerm_monitor_data_collection_endpoint" "test" {
  name                          = "acctestmdce-%[1]d"
  resource_group_name           = azurerm_resource_group.test.name
  location                      = azurerm_resource_group.test.location
  kind                          = "Windows"
  public_network_access_enabled = false
  description                   = "acc test monitor_data_collection_endpoint preflight"
  tags = {
    ENV = "test"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

// "notaregion" passes local validation (enhanced location validation is disabled) but is rejected by Azure preflight.
func (r MonitorDataCollectionEndpointResource) preflightRejected(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    enhanced_validation {
      locations         = false
      preflight_enabled = true
    }
  }
}

resource "azurerm_monitor_data_collection_endpoint" "test" {
  name                = "acctestmdce-%[1]d"
  resource_group_name = "acctestRG-DataCollectionEndpoint-%[1]d"
  location            = "notaregion"
}
`, data.RandomInteger)
}

func (r MonitorDataCollectionEndpointResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-DataCollectionEndpoint-%[1]d"
  location = "%[2]s"
}
`, data.RandomInteger, data.Locations.Primary)
}
