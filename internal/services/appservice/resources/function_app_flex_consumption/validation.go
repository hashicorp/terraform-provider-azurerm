// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package function_app_flex_consumption

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/validate"
)

func (r Resource) ValidateRawResourceConfig() []schema.ValidateRawResourceConfigFunc {
	return []schema.ValidateRawResourceConfigFunc{
		powerShellRuntimeVersionEndOfLife(time.Now),
	}
}

// powerShellRuntimeVersionEndOfLife warns on `runtime_version` because a field validator can't see `runtime_name`.
func powerShellRuntimeVersionEndOfLife(now func() time.Time) schema.ValidateRawResourceConfigFunc {
	return func(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
		runtimeName, ok := knownConfigString(req.RawConfig, "runtime_name")
		if !ok || runtimeName != string(webapps.RuntimeNamePowershell) {
			return
		}

		runtimeVersion, ok := knownConfigString(req.RawConfig, "runtime_version")
		if !ok {
			return
		}

		warnings, _ := validate.PowerShellVersionEndOfLife(false, now)(runtimeVersion, "runtime_version")
		for _, warning := range warnings {
			resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
				Severity:      diag.Warning,
				Summary:       warning,
				AttributePath: cty.GetAttrPath("runtime_version"),
			})
		}
	}
}

func knownConfigString(config cty.Value, attribute string) (string, bool) {
	if config.IsNull() || !config.IsKnown() || !config.Type().IsObjectType() || !config.Type().HasAttribute(attribute) {
		return "", false
	}

	value := config.GetAttr(attribute)
	if value.IsNull() || !value.IsKnown() || !value.Type().Equals(cty.String) {
		return "", false
	}

	return value.AsString(), true
}
