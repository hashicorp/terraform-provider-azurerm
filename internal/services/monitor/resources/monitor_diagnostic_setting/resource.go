// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_diagnostic_setting

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "resource_uri:target_resource_id,name" -test-name managementGroup

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/insights/2021-05-01-preview/diagnosticsettings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/resources/monitor_diagnostic_setting/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const monitorDiagnosticSettingResourceName = "azurerm_monitor_diagnostic_setting"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Diagnostic Setting for an existing Resource.",
		Create:      resourceMonitorDiagnosticSettingCreate,
		Read:        resourceMonitorDiagnosticSettingRead,
		Update:      resourceMonitorDiagnosticSettingUpdate,
		Delete:      resourceMonitorDiagnosticSettingDelete,

		Importer: pluginsdk.ImporterValidatingIdentity(&diagnosticsettings.ScopedDiagnosticSettingId{}),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&diagnosticsettings.ScopedDiagnosticSettingId{}),
		},

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.DiagnosticSettingV0ToV1{},
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(60 * time.Minute),
		},

		Schema: monitorDiagnosticSettingSchema(),
	}
}
