// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package application_insights_api_key_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/applicationinsights/2015-05-01/componentapikeysapis"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	applicationinsightsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/applicationinsights/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApplicationInsightsApiKeyResource struct{}

func TestAccApplicationInsightsAPIKey_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.multipleKeys(data),
		},
	}, "")
}

func TestAccApplicationInsightsAPIKey_no_permission(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.basic(data, "[]", "[]"),
			ExpectError: regexp.MustCompile("at least one read or write permission must be defined"),
		},
	})
}

func TestAccApplicationInsightsAPIKey_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "[]", `["annotations"]`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("0"),
				check.That(data.ResourceName).Key("write_permissions.#").HasValue("1"),
			),
		},
		{
			Config:      r.requiresImport(data, "[]", `["annotations"]`),
			ExpectError: acceptance.RequiresImportError("azurerm_application_insights_api_key"),
		},
	})
}

func TestAccApplicationInsightsAPIKey_read_telemetry_permissions(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, `["aggregate", "api", "draft", "extendqueries", "search"]`, "[]"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("5"),
				check.That(data.ResourceName).Key("write_permissions.#").HasValue("0"),
			),
		},
		data.ImportStep("api_key"),
	})
}

func TestAccApplicationInsightsAPIKey_write_annotations_permission(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "[]", `["annotations"]`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("0"),
				check.That(data.ResourceName).Key("write_permissions.#").HasValue("1"),
			),
		},
		data.ImportStep("api_key"),
	})
}

func TestAccApplicationInsightsAPIKey_authenticate_permission(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, `["agentconfig"]`, "[]"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("1"),
				check.That(data.ResourceName).Key("write_permissions.#").HasValue("0"),
			),
		},
		data.ImportStep("api_key"),
	})
}

func TestAccApplicationInsightsAPIKey_full_permissions(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "test")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, `["agentconfig", "aggregate", "api", "draft", "extendqueries", "search"]`, `["annotations"]`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("6"),
				check.That(data.ResourceName).Key("write_permissions.#").HasValue("1"),
			),
		},
		data.ImportStep("api_key"),
	})
}

func TestAccApplicationInsightsAPIKey_multiple_keys(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_application_insights_api_key", "read_key")
	r := ApplicationInsightsApiKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.multipleKeys(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("read_permissions.#").HasValue("6"),
			),
		},
		data.ImportStep("api_key"),
	})
}

func (t ApplicationInsightsApiKeyResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := componentapikeysapis.ParseApiKeyID(state.Attributes["id"])
	if err != nil {
		return nil, err
	}

	resp, err := applicationinsightsclient.From(clients).APIKeysClient.APIKeysGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s", id)
	}

	return pointer.To(resp.Model != nil), nil
}

func (ApplicationInsightsApiKeyResource) basic(data acceptance.TestData, readPerms, writePerms string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_api_key" "test" {
  name                    = "acctestappinsightsapikey-%d"
  application_insights_id = azurerm_application_insights.test.id
  read_permissions        = %s
  write_permissions       = %s
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, readPerms, writePerms)
}

func (ApplicationInsightsApiKeyResource) multipleKeys(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_api_key" "read_key" {
  name                    = "acctestappinsightsapikeyread-%d"
  application_insights_id = azurerm_application_insights.test.id
  read_permissions        = ["agentconfig", "aggregate", "api", "draft", "extendqueries", "search"]
}

resource "azurerm_application_insights_api_key" "write_key" {
  name                    = "acctestappinsightsapikeywrite-%d"
  application_insights_id = azurerm_application_insights.test.id
  write_permissions       = ["annotations"]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (ApplicationInsightsApiKeyResource) requiresImport(data acceptance.TestData, readPerms, writePerms string) string {
	template := ApplicationInsightsApiKeyResource{}.basic(data, readPerms, writePerms)
	return fmt.Sprintf(`
%s

resource "azurerm_application_insights_api_key" "import" {
  name                    = azurerm_application_insights_api_key.test.name
  application_insights_id = azurerm_application_insights_api_key.test.application_insights_id
  read_permissions        = azurerm_application_insights_api_key.test.read_permissions
  write_permissions       = azurerm_application_insights_api_key.test.write_permissions
}
`, template)
}
