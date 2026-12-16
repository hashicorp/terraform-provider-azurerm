// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bot_channels_registration_test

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

type BotChannelsRegistrationResource struct{}

func TestAccBotChannelsRegistration_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_channels_registration", "test")
	r := BotChannelsRegistrationResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.completeConfig(data),
		},
	}, "")
}

func TestAccBotChannelsRegistration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_channels_registration", "test")
	r := BotChannelsRegistrationResource{}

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

func TestAccBotChannelsRegistration_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_channels_registration", "test")
	r := BotChannelsRegistrationResource{}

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
		{
			Config: r.withoutCMKKeyVaultURL(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
	})
}

func TestAccBotChannelsRegistration_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_channels_registration", "test")
	r := BotChannelsRegistrationResource{}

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

func TestAccBotChannelsRegistration_streamingEndpointEnabled(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_bot_channels_registration", "test")
	r := BotChannelsRegistrationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.streamingEndpointEnabled(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
		{
			Config: r.streamingEndpointEnabled(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("developer_app_insights_api_key"),
	})
}

func (r BotChannelsRegistrationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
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

func (r BotChannelsRegistrationResource) basicConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_bot_channels_registration" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  sku                     = "F0"
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id
}
`, r.template(data), data.RandomInteger)
}

func (r BotChannelsRegistrationResource) updateConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

%[1]s

resource "azurerm_bot_channels_registration" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id
  sku                     = "F0"

  endpoint                              = "https://example2.com"
  developer_app_insights_api_key        = "IamAFakeKeyToTestTheAttribute00000000000"
  developer_app_insights_application_id = azurerm_application_insights.test2.app_id
  developer_app_insights_key            = azurerm_application_insights.test2.instrumentation_key

  description                   = "TestDescription2"
  public_network_access_enabled = false
  icon_url                      = "http://myprofile/myicon2.png"
  cmk_key_vault_url             = azurerm_key_vault_key.test2.id

  tags = {
    environment = "Test2"
  }
}
`, r.keyVaultTemplate(data), data.RandomInteger, data.RandomString)
}

func (r BotChannelsRegistrationResource) completeConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

%[1]s

resource "azurerm_bot_channels_registration" "test" {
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

  description                   = "TestDescription"
  public_network_access_enabled = true
  icon_url                      = "http://myprofile/myicon.png"
  cmk_key_vault_url             = azurerm_key_vault_key.test.id

  tags = {
    environment = "Test"
  }
}
`, r.keyVaultTemplate(data), data.RandomInteger)
}

func (r BotChannelsRegistrationResource) withoutCMKKeyVaultURL(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

%[1]s

resource "azurerm_bot_channels_registration" "test" {
  name                    = "acctestdf%[2]d"
  location                = "global"
  resource_group_name     = azurerm_resource_group.test.name
  microsoft_app_id        = azuread_application_registration.test.client_id
  microsoft_app_type      = "SingleTenant"
  microsoft_app_tenant_id = data.azurerm_client_config.current.tenant_id
  sku                     = "F0"

  endpoint                              = "https://example2.com"
  developer_app_insights_api_key        = "IamAFakeKeyToTestTheAttribute00000000000"
  developer_app_insights_application_id = azurerm_application_insights.test2.app_id
  developer_app_insights_key            = azurerm_application_insights.test2.instrumentation_key

  description                   = "TestDescription2"
  public_network_access_enabled = false
  icon_url                      = "http://myprofile/myicon2.png"

  tags = {
    environment = "Test2"
  }
}
`, r.keyVaultTemplate(data), data.RandomInteger)
}

func (r BotChannelsRegistrationResource) streamingEndpointEnabled(data acceptance.TestData, streamingEndpointEnabled bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

%[1]s

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctestUAI-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_bot_channels_registration" "test" {
  name                                    = "acctestdf%[2]d"
  location                                = "global"
  resource_group_name                     = azurerm_resource_group.test.name
  sku                                     = "F0"
  microsoft_app_id                        = azuread_application_registration.test.client_id
  microsoft_app_type                      = "UserAssignedMSI"
  microsoft_app_tenant_id                 = data.azurerm_client_config.current.tenant_id
  microsoft_app_user_assigned_identity_id = azurerm_user_assigned_identity.test.id
  streaming_endpoint_enabled              = %[3]t
}
`, r.template(data), data.RandomInteger, streamingEndpointEnabled)
}

func (BotChannelsRegistrationResource) template(data acceptance.TestData) string {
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

func (r BotChannelsRegistrationResource) keyVaultTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

data "azuread_service_principal" "test" {
  display_name = "Bot Service CMEK Prod"
}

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

resource "azurerm_application_insights" "test2" {
  name                = "acctestappinsights2-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_application_insights_api_key" "test2" {
  name                    = "acctestappinsightsapikey2-%[2]d"
  application_insights_id = azurerm_application_insights.test2.id
  read_permissions        = ["aggregate", "api", "draft", "extendqueries", "search"]
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv-%[3]s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  purge_protection_enabled   = true
  soft_delete_retention_days = 7
}

resource "azurerm_key_vault_access_policy" "test" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.current.tenant_id
  object_id    = data.azurerm_client_config.current.object_id

  key_permissions    = ["Get", "Create", "Delete", "List", "Restore", "Recover", "UnwrapKey", "WrapKey", "Purge", "Encrypt", "Decrypt", "Sign", "Verify", "GetRotationPolicy"]
  secret_permissions = ["Get"]
}

resource "azurerm_key_vault_access_policy" "test2" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.current.tenant_id
  object_id    = data.azuread_service_principal.test.object_id

  key_permissions    = ["Get", "Create", "Delete", "List", "Restore", "Recover", "UnwrapKey", "WrapKey", "Purge", "Encrypt", "Decrypt", "Sign", "Verify", "GetRotationPolicy"]
  secret_permissions = ["Get"]
}

resource "azurerm_key_vault_key" "test" {
  name         = "acctestkvkey-%[3]s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048
  key_opts     = ["decrypt", "encrypt", "sign", "unwrapKey", "verify", "wrapKey"]

  depends_on = [
    azurerm_key_vault_access_policy.test,
    azurerm_key_vault_access_policy.test2,
  ]
}

resource "azurerm_key_vault_key" "test2" {
  name         = "acctestkvkey2-%[3]s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048
  key_opts     = ["decrypt", "encrypt", "sign", "unwrapKey", "verify", "wrapKey"]

  depends_on = [
    azurerm_key_vault_access_policy.test,
    azurerm_key_vault_access_policy.test2,
  ]
}
`, r.template(data), data.RandomInteger, data.RandomString)
}
