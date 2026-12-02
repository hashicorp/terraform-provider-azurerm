// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bot_channel_sms_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	botclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/bot/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/kermit/sdk/botservice/2021-05-01-preview/botservice"
)

type BotChannelSMSResource struct{}

func TestAccBotChannelSMS_regressionTest(t *testing.T) {
	skipSMSChannel(t)

	data := acceptance.BuildTestData(t, "azurerm_bot_channel_sms", "test")
	r := BotChannelSMSResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccBotChannelSMS_basic(t *testing.T) {
	skipSMSChannel(t)

	data := acceptance.BuildTestData(t, "azurerm_bot_channel_sms", "test")
	r := BotChannelSMSResource{}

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

func TestAccBotChannelSMS_requiresImport(t *testing.T) {
	skipSMSChannel(t)

	data := acceptance.BuildTestData(t, "azurerm_bot_channel_sms", "test")
	r := BotChannelSMSResource{}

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

func (t BotChannelSMSResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseBotServiceChannelID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := botclient.From(clients).ChannelClient.Get(ctx, id.ResourceGroupName, id.BotServiceName, string(botservice.ChannelNameSmsChannel))
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %v", id.String(), err)
	}

	return pointer.To(resp.Properties != nil), nil
}

func (BotChannelSMSResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_bot_channel_sms" "test" {
  bot_name                        = azurerm_bot_channels_registration.test.name
  location                        = azurerm_bot_channels_registration.test.location
  resource_group_name             = azurerm_resource_group.test.name
  sms_channel_account_security_id = "%s"
  sms_channel_auth_token          = "%s"
  phone_number                    = "%s"
}
`, BotChannelsRegistrationResource{}.basicConfig(data), os.Getenv("ARM_TEST_SMS_CHANNEL_ACCOUNT_SECURITY_ID"), os.Getenv("ARM_TEST_SMS_CHANNEL_AUTH_TOKEN"), os.Getenv("ARM_TEST_PHONE_NUMBER"))
}

func (r BotChannelSMSResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_bot_channel_sms" "import" {
  bot_name                        = azurerm_bot_channel_sms.test.bot_name
  location                        = azurerm_bot_channel_sms.test.location
  resource_group_name             = azurerm_bot_channel_sms.test.resource_group_name
  sms_channel_account_security_id = azurerm_bot_channel_sms.test.sms_channel_account_security_id
  sms_channel_auth_token          = azurerm_bot_channel_sms.test.sms_channel_auth_token
  phone_number                    = azurerm_bot_channel_sms.test.phone_number
}
`, r.basic(data))
}

func skipSMSChannel(t *testing.T) {
	if os.Getenv("ARM_TEST_SMS_CHANNEL_ACCOUNT_SECURITY_ID") == "" || os.Getenv("ARM_TEST_SMS_CHANNEL_AUTH_TOKEN") == "" || os.Getenv("ARM_TEST_PHONE_NUMBER") == "" {
		t.Skip("Skipping as one of `ARM_TEST_SMS_CHANNEL_ACCOUNT_SECURITY_ID`, `ARM_TEST_SMS_CHANNEL_AUTH_TOKEN`, `ARM_TEST_PHONE_NUMBER` was not specified")
	}
}
