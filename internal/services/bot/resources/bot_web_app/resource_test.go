// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bot_web_app_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	botclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/bot/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type BotWebAppResource struct{}

func TestAccBotWebApp_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_web_app", "test")
	r := BotWebAppResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.completeConfig(data),
		},
	}, "")
}

func TestAccBotWebApp_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_web_app", "test")
	r := BotWebAppResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
	})
}

func TestAccBotWebApp_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_web_app", "test")
	r := BotWebAppResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
		{
			Config: r.completeConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
		{
			Config: r.updateConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
	})
}

func TestAccBotWebApp_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_web_app", "test")
	r := BotWebAppResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.completeConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
	})
}

func TestAccBotWebApp_userAssignedMSI(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_web_app", "test")
	r := BotWebAppResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.userAssignedMSI(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r BotWebAppResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseBotServiceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := botclient.From(clients).BotClient.Get(ctx, id.ResourceGroupName, id.BotServiceName)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %v", id.String(), err)
	}

	return pointer.To(resp.Properties != nil), nil
}

func (r BotWebAppResource) basicConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_bot_web_app" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  sku                     = "F0"
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id

  tags = {
    environment = "Test"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r BotWebAppResource) updateConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_bot_web_app" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  sku                     = "F0"
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id

  tags = {
    environment = "Test2"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r BotWebAppResource) completeConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_application_insights" "test" {
  name                = "acctestappinsights-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_api_key" "test" {
  name                    = "acctestappinsightsapikey-%[2]d"
  application_insights_id = azurerm_application_insights.test.id
  read_permissions        = ["aggregate", "api", "draft", "extendqueries", "search"]
}

resource "azurerm_bot_web_app" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id
  sku                     = "F0"

  endpoint                              = "https://example.com"
  developer_app_insights_api_key        = "IamAFakeKeyToTestTheAttribute00000000000"
  developer_app_insights_application_id = azurerm_application_insights.test.app_id
  developer_app_insights_key            = azurerm_application_insights.test.instrumentation_key

  tags = {
    environment = "Test"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r BotWebAppResource) userAssignedMSI(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctestUAI-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_bot_web_app" "test" {
  name                = "acctestdf%[2]d"
  location            = "global"
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "F0"

  microsoft_app_id                        = azuread_application_registration.test.client_id
  microsoft_app_type                      = "UserAssignedMSI"
  microsoft_app_tenant_id                 = data.azurerm_client_config.current.tenant_id
  microsoft_app_user_assigned_identity_id = azurerm_user_assigned_identity.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r BotWebAppResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azuread_application_registration" "test" {
  display_name = "acctestReg-%[1]d"
}
`, data.RandomInteger, data.Locations.Primary)
}
