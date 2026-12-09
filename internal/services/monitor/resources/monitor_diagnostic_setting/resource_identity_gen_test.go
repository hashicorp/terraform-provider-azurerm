// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_diagnostic_setting_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	customstatecheck "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/statecheck"
)

func TestAccMonitorDiagnosticSetting_resourceIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_diagnostic_setting", "test")
	r := MonitorDiagnosticSettingResource{}

	checkedFields := map[string]struct{}{
		"name":         {},
		"resource_uri": {},
	}

	data.ResourceIdentityTest(t, []acceptance.TestStep{
		{
			Config: r.managementGroup(data),
			ConfigStateChecks: []statecheck.StateCheck{
				customstatecheck.ExpectAllIdentityFieldsAreChecked("azurerm_monitor_diagnostic_setting.test", checkedFields),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_monitor_diagnostic_setting.test", tfjsonpath.New("name"), tfjsonpath.New("name")),
				statecheck.ExpectIdentityValueMatchesStateAtPath("azurerm_monitor_diagnostic_setting.test", tfjsonpath.New("resource_uri"), tfjsonpath.New("target_resource_id")),
			},
		},
		data.ImportBlockWithResourceIdentityStep(false),
		data.ImportBlockWithIDStep(false),
	}, false)
}
