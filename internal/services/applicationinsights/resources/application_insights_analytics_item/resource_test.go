// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package application_insights_analytics_item_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/applicationinsights/2015-05-01/analyticsitemsapis"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	applicationinsightsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/applicationinsights/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/applicationinsights/resources/application_insights_analytics_item"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApplicationInsightsAnalyticsItemResource struct{}

func TestAccApplicationInsightsAnalyticsItem_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test")
	r := ApplicationInsightsAnalyticsItemResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccApplicationInsightsAnalyticsItem_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test")
	r := ApplicationInsightsAnalyticsItemResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("name").HasValue("testquery"),
				check.That(data.ResourceName).Key("scope").HasValue("shared"),
				check.That(data.ResourceName).Key("type").HasValue("query"),
				check.That(data.ResourceName).Key("content").HasValue("requests #test"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApplicationInsightsAnalyticsItem_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test")
	r := ApplicationInsightsAnalyticsItemResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("name").HasValue("testquery"),
				check.That(data.ResourceName).Key("scope").HasValue("shared"),
				check.That(data.ResourceName).Key("type").HasValue("query"),
				check.That(data.ResourceName).Key("content").HasValue("requests #test"),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic2(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("name").HasValue("testquery"),
				check.That(data.ResourceName).Key("scope").HasValue("shared"),
				check.That(data.ResourceName).Key("type").HasValue("query"),
				check.That(data.ResourceName).Key("content").HasValue("requests #updated"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApplicationInsightsAnalyticsItem_multiple(t *testing.T) {
	r1 := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test1")
	r2 := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test2")
	r3 := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test3")
	r := ApplicationInsightsAnalyticsItemResource{}

	r1.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.multiple(r1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(r1.ResourceName).ExistsInAzure(r),
				check.That(r2.ResourceName).ExistsInAzure(r),
				check.That(r3.ResourceName).ExistsInAzure(r),
				check.That(r1.ResourceName).Key("name").HasValue("testquery1"),
				check.That(r1.ResourceName).Key("scope").HasValue("shared"),
				check.That(r1.ResourceName).Key("type").HasValue("query"),
				check.That(r1.ResourceName).Key("content").HasValue("requests #test1"),
				check.That(r2.ResourceName).Key("name").HasValue("testquery2"),
				check.That(r2.ResourceName).Key("scope").HasValue("user"),
				check.That(r2.ResourceName).Key("type").HasValue("query"),
				check.That(r2.ResourceName).Key("content").HasValue("requests #test2"),
				check.That(r3.ResourceName).Key("name").HasValue("testfunction1"),
				check.That(r3.ResourceName).Key("scope").HasValue("shared"),
				check.That(r3.ResourceName).Key("type").HasValue("function"),
				check.That(r3.ResourceName).Key("content").HasValue("requests #test3"),
				check.That(r3.ResourceName).Key("function_alias").HasValue("myfunction"),
			),
		},
		r1.ImportStep(),
		r2.ImportStep(),
		r3.ImportStep(),
	})
}

func TestAccApplicationInsightsAnalyticsItem_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_analytics_item", "test")
	r := ApplicationInsightsAnalyticsItemResource{}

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

func (t ApplicationInsightsAnalyticsItemResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, itemId, err := application_insights_analytics_item.ParseGeneratedAnalyticsItemId(state.ID)
	if err != nil {
		return nil, err
	}

	options := analyticsitemsapis.AnalyticsItemsGetOperationOptions{
		Id: pointer.To(itemId),
	}

	resp, err := applicationinsightsclient.From(clients).AnalyticsItemsClient.AnalyticsItemsGet(ctx, *id, options)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (ApplicationInsightsAnalyticsItemResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-appinsights-%d"
  location = "%s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_analytics_item" "test" {
  name                    = "testquery"
  application_insights_id = azurerm_application_insights.test.id
  content                 = "requests #test"
  scope                   = "shared"
  type                    = "query"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (ApplicationInsightsAnalyticsItemResource) basic2(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-appinsights-%d"
  location = "%s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_analytics_item" "test" {
  name                    = "testquery"
  application_insights_id = azurerm_application_insights.test.id
  content                 = "requests #updated"
  scope                   = "shared"
  type                    = "query"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (ApplicationInsightsAnalyticsItemResource) multiple(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-appinsights-%d"
  location = "%s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_analytics_item" "test1" {
  name                    = "testquery1"
  application_insights_id = azurerm_application_insights.test.id
  content                 = "requests #test1"
  scope                   = "shared"
  type                    = "query"
}

resource "azurerm_application_insights_analytics_item" "test2" {
  name                    = "testquery2"
  application_insights_id = azurerm_application_insights.test.id
  content                 = "requests #test2"
  scope                   = "user"
  type                    = "query"
}

resource "azurerm_application_insights_analytics_item" "test3" {
  name                    = "testfunction1"
  application_insights_id = azurerm_application_insights.test.id
  content                 = "requests #test3"
  scope                   = "shared"
  type                    = "function"
  function_alias          = "myfunction"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (ApplicationInsightsAnalyticsItemResource) requiresImport(data acceptance.TestData) string {
	template := ApplicationInsightsAnalyticsItemResource{}.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_application_insights_analytics_item" "import" {
  name                    = azurerm_application_insights_analytics_item.test.name
  application_insights_id = azurerm_application_insights_analytics_item.test.application_insights_id
  type                    = azurerm_application_insights_analytics_item.test.type
  scope                   = azurerm_application_insights_analytics_item.test.scope
  content                 = azurerm_application_insights_analytics_item.test.content
}
`, template)
}
