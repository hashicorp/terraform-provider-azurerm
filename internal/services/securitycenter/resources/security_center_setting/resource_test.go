// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_setting_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2022-05-01/settings"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	securitycenterclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/securitycenter/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SecurityCenterSettingResource struct{}

func TestAccSecurityCenterSetting_sequential(t *testing.T) {
	// there is only one workspace with the same name could exist, so run the tests in sequence.
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"setting": {
			"update":         testAccSecurityCenterSetting_update,
			"requiresImport": testAccSecurityCenterSetting_requiresImport,
		},
	})
}

func testAccSecurityCenterSetting_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_setting", "test")
	r := SecurityCenterSettingResource{}

	// lintignore:AT001
	testcases := []acceptance.TestStep{
		{
			Config: r.cfg("MCAS", true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("setting_name").HasValue("MCAS"),
				check.That(data.ResourceName).Key("enabled").HasValue("true"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cfg("MCAS", false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("setting_name").HasValue("MCAS"),
				check.That(data.ResourceName).Key("enabled").HasValue("false"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cfg("WDATP", true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("setting_name").HasValue("WDATP"),
				check.That(data.ResourceName).Key("enabled").HasValue("true"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cfg("WDATP", false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("setting_name").HasValue("WDATP"),
				check.That(data.ResourceName).Key("enabled").HasValue("false"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cfg("Sentinel", true),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
		data.ImportStep(),
		{
			Config: r.cfg("Sentinel", false),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
		data.ImportStep(),
	}

	data.ResourceSequentialTest(t, r, testcases)
}

func testAccSecurityCenterSetting_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_setting", "test")
	r := SecurityCenterSettingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.cfg("MCAS", true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
		// reset
		{
			Config: r.cfg("MCAS", false),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
	})
}

func (SecurityCenterSettingResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := settings.ParseSettingID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := securitycenterclient.From(clients).SettingClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("checking for presence of existing %s: %v", id, err)
	}

	if resp.Model == nil {
		return pointer.To(false), nil
	}

	if alertSyncSettings, ok := resp.Model.(settings.AlertSyncSettings); ok {
		if alertSyncSettings.Properties == nil {
			return pointer.To(false), nil
		}
		return pointer.To(alertSyncSettings.Properties.Enabled), nil
	}
	if dataExportSettings, ok := resp.Model.(settings.DataExportSettings); ok {
		if dataExportSettings.Properties == nil {
			return pointer.To(false), nil
		}
		return pointer.To(dataExportSettings.Properties.Enabled), nil
	}

	return pointer.To(false), nil
}

func (SecurityCenterSettingResource) Destroy(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	client := securitycenterclient.From(clients).SettingClient
	id, err := settings.ParseSettingID(state.ID)
	if err != nil {
		return nil, err
	}

	setting := settings.DataExportSettings{
		Properties: &settings.DataExportSettingProperties{
			Enabled: false,
		},
	}

	if _, err := client.Update(ctx, *id, setting); err != nil {
		return nil, fmt.Errorf("disabling %s: %+v", id, err)
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("checking for presence of existing %s: %v", id, err)
	}

	if resp.Model == nil {
		return pointer.To(false), nil
	}

	if alertSyncSettings, ok := resp.Model.(settings.AlertSyncSettings); ok {
		if alertSyncSettings.Properties == nil || !alertSyncSettings.Properties.Enabled {
			return pointer.To(false), nil
		}
	}
	if dataExportSettings, ok := resp.Model.(settings.DataExportSettings); ok {
		if dataExportSettings.Properties == nil || !dataExportSettings.Properties.Enabled {
			return pointer.To(false), nil
		}
	}

	return pointer.To(true), nil
}

func (SecurityCenterSettingResource) cfg(settingName string, enabled bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_security_center_setting" "test" {
  setting_name = "%s"
  enabled      = "%t"
}
`, settingName, enabled)
}

func (r SecurityCenterSettingResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_security_center_setting" "import" {
  setting_name = azurerm_security_center_setting.test.setting_name
  enabled      = azurerm_security_center_setting.test.enabled
}
`, r.cfg("MCAS", true))
}
