// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_private_link_scoped_service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/insights/2019-10-17-preview/privatelinkscopedresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MonitorPrivateLinkScopedServiceResource struct{}

func TestAccMonitorPrivateLinkScopedService_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_private_link_scoped_service", "test")
	r := MonitorPrivateLinkScopedServiceResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccMonitorPrivateLinkScopedService_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_private_link_scoped_service", "test")
	r := MonitorPrivateLinkScopedServiceResource{}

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

func TestAccMonitorPrivateLinkScopedService_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_private_link_scoped_service", "test")
	r := MonitorPrivateLinkScopedServiceResource{}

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

func TestAccMonitorPrivateLinkScopedService_dataCollectionEndpoint(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_private_link_scoped_service", "test")
	r := MonitorPrivateLinkScopedServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataCollectionEndpoint(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r MonitorPrivateLinkScopedServiceResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := privatelinkscopedresources.ParseScopedResourceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := monitorclient.From(client).PrivateLinkScopedResourcesClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r MonitorPrivateLinkScopedServiceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-plss-%d"
  location = "%s"
}

resource "azurerm_monitor_private_link_scope" "test" {
  name                = "acctest-pls-%d"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_application_insights" "test" {
  name                = "acctest-appinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_monitor_private_link_scoped_service" "test" {
  name                = "acctest-plss-%d"
  resource_group_name = azurerm_resource_group.test.name
  scope_name          = azurerm_monitor_private_link_scope.test.name
  linked_resource_id  = azurerm_application_insights.test.id
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (r MonitorPrivateLinkScopedServiceResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_private_link_scoped_service" "import" {
  name                = azurerm_monitor_private_link_scoped_service.test.name
  resource_group_name = azurerm_monitor_private_link_scoped_service.test.resource_group_name
  scope_name          = azurerm_monitor_private_link_scoped_service.test.scope_name
  linked_resource_id  = azurerm_monitor_private_link_scoped_service.test.linked_resource_id
}
`, r.basic(data))
}

func (r MonitorPrivateLinkScopedServiceResource) dataCollectionEndpoint(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-plss-%d"
  location = "%s"
}

resource "azurerm_monitor_data_collection_endpoint" "test" {
  name                          = "acctest-dce-%d"
  resource_group_name           = azurerm_resource_group.test.name
  location                      = azurerm_resource_group.test.location
  public_network_access_enabled = false
}

resource "azurerm_monitor_private_link_scope" "test" {
  name                = "acctest-pls-%d"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_monitor_private_link_scoped_service" "test" {
  name                = "acctest-plss-%d"
  resource_group_name = azurerm_resource_group.test.name
  scope_name          = azurerm_monitor_private_link_scope.test.name
  linked_resource_id  = azurerm_monitor_data_collection_endpoint.test.id
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}
