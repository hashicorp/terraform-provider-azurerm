// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package function_app_flex_consumption

import (
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

func TestPowerShellRuntimeVersionEndOfLifeRetired(t *testing.T) {
	now := time.Date(2027, time.June, 1, 0, 0, 0, 0, time.UTC)
	for version, expected := range map[string]string{
		"7":   "Use PowerShell 7.6 as PowerShell 7.0 has reached end-of-life on December 03 2022 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		"7.0": "Use PowerShell 7.6 as PowerShell 7.0 has reached end-of-life on December 03 2022 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		"7.2": "Use PowerShell 7.6 as PowerShell 7.2 has reached end-of-life on November 08 2024 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		"7.4": "Use PowerShell 7.6 as PowerShell 7.4 has reached end-of-life on November 10 2026 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
	} {
		t.Run(version, func(t *testing.T) {
			diagnostics := validateFlexRuntime(t, now, cty.StringVal("powershell"), cty.StringVal(version))
			assertFlexRuntimeVersionWarning(t, diagnostics, expected)
		})
	}
}

func TestPowerShellRuntimeVersionEndOfLifeSupportedVersion(t *testing.T) {
	if diagnostics := validateFlexRuntime(t, time.Date(2027, time.June, 1, 0, 0, 0, 0, time.UTC), cty.StringVal("powershell"), cty.StringVal("7.6")); len(diagnostics) != 0 {
		t.Fatalf("expected no diagnostics before 7.6 is close to end of life, got %#v", diagnostics)
	}

	expected := "PowerShell 7.6 has reached end-of-life on November 14 2028 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade."
	for _, now := range []time.Time{
		time.Date(2028, time.November, 14, 0, 0, 0, 0, time.UTC),
		time.Date(2029, time.January, 1, 0, 0, 0, 0, time.UTC),
	} {
		t.Run(now.Format(time.RFC3339), func(t *testing.T) {
			assertFlexRuntimeVersionWarning(t, validateFlexRuntime(t, now, cty.StringVal("powershell"), cty.StringVal("7.6")), expected)
		})
	}
}

func TestPowerShellRuntimeVersionEndOfLifeIgnoresOtherConfigurations(t *testing.T) {
	now := time.Date(2027, time.June, 1, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		runtimeName    cty.Value
		runtimeVersion cty.Value
	}{
		"node":                       {cty.StringVal("node"), cty.StringVal("7.4")},
		"python":                     {cty.StringVal("python"), cty.StringVal("7.4")},
		"java":                       {cty.StringVal("java"), cty.StringVal("7.4")},
		"dotnet-isolated":            {cty.StringVal("dotnet-isolated"), cty.StringVal("7.4")},
		"custom":                     {cty.StringVal("custom"), cty.StringVal("7.4")},
		"runtime name casing":        {cty.StringVal("PowerShell"), cty.StringVal("7.4")},
		"version not in table":       {cty.StringVal("powershell"), cty.StringVal("7.8")},
		"major version not in table": {cty.StringVal("powershell"), cty.StringVal("8")},
		"null runtime name":          {cty.NullVal(cty.String), cty.StringVal("7.4")},
		"unknown runtime name":       {cty.UnknownVal(cty.String), cty.StringVal("7.4")},
		"null runtime version":       {cty.StringVal("powershell"), cty.NullVal(cty.String)},
		"unknown runtime version":    {cty.StringVal("powershell"), cty.UnknownVal(cty.String)},
	} {
		t.Run(name, func(t *testing.T) {
			if diagnostics := validateFlexRuntime(t, now, tc.runtimeName, tc.runtimeVersion); len(diagnostics) != 0 {
				t.Fatalf("expected no diagnostics, got %#v", diagnostics)
			}
		})
	}

	configType := cty.Object(map[string]cty.Type{"runtime_name": cty.String, "runtime_version": cty.String})
	for name, config := range map[string]cty.Value{
		"null configuration":    cty.NullVal(configType),
		"unknown configuration": cty.UnknownVal(configType),
	} {
		t.Run(name, func(t *testing.T) {
			resp := schema.ValidateResourceConfigFuncResponse{}
			powerShellRuntimeVersionEndOfLife(fixedClock(now))(t.Context(), schema.ValidateResourceConfigFuncRequest{RawConfig: config}, &resp)
			if len(resp.Diagnostics) != 0 {
				t.Fatalf("expected no diagnostics, got %#v", resp.Diagnostics)
			}
		})
	}
}

func TestPowerShellRuntimeVersionEndOfLifeConfigValidation(t *testing.T) {
	resource := sdk.WrappedResource(Resource{})
	if len(resource.ValidateRawResourceConfigFuncs) != 1 {
		t.Fatalf("expected the resource to register 1 raw config validation func, got %d", len(resource.ValidateRawResourceConfigFuncs))
	}
	resource.ValidateRawResourceConfigFuncs = []schema.ValidateRawResourceConfigFunc{
		powerShellRuntimeVersionEndOfLife(fixedClock(time.Date(2027, time.June, 1, 0, 0, 0, 0, time.UTC))),
	}

	configSchema := resource.CoreConfigSchema()
	config, err := configSchema.CoerceValue(cty.ObjectVal(map[string]cty.Value{
		"name":                        cty.StringVal("example-function-app"),
		"resource_group_name":         cty.StringVal("example-resources"),
		"location":                    cty.StringVal("westeurope"),
		"service_plan_id":             cty.StringVal("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.Web/serverFarms/example-plan"),
		"storage_container_type":      cty.StringVal("blobContainer"),
		"storage_container_endpoint":  cty.StringVal("https://example.blob.core.windows.net/example"),
		"storage_authentication_type": cty.StringVal("SystemAssignedIdentity"),
		"runtime_name":                cty.StringVal("powershell"),
		"runtime_version":             cty.StringVal("7.4"),
		"site_config":                 cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
	}))
	if err != nil {
		t.Fatal(err)
	}
	packed, err := msgpack.Marshal(config, configSchema.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}

	server := schema.NewGRPCProviderServer(&schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			Resource{}.ResourceType(): resource,
		},
	})
	resp, err := server.ValidateResourceTypeConfig(t.Context(), &tfprotov5.ValidateResourceTypeConfigRequest{
		TypeName: Resource{}.ResourceType(),
		Config:   &tfprotov5.DynamicValue{MsgPack: packed},
	})
	if err != nil {
		t.Fatal(err)
	}

	expected := &tfprotov5.Diagnostic{
		Severity:  tfprotov5.DiagnosticSeverityWarning,
		Summary:   "Use PowerShell 7.6 as PowerShell 7.4 has reached end-of-life on November 10 2026 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		Attribute: tftypes.NewAttributePath().WithAttributeName("runtime_version"),
	}
	if len(resp.Diagnostics) != 1 || !reflect.DeepEqual(resp.Diagnostics[0], expected) {
		t.Fatalf("expected one runtime_version warning and no errors, got %#v", resp.Diagnostics)
	}
}

func validateFlexRuntime(t *testing.T, now time.Time, runtimeName, runtimeVersion cty.Value) diag.Diagnostics {
	resp := schema.ValidateResourceConfigFuncResponse{}
	powerShellRuntimeVersionEndOfLife(fixedClock(now))(t.Context(), schema.ValidateResourceConfigFuncRequest{
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"runtime_name":    runtimeName,
			"runtime_version": runtimeVersion,
		}),
	}, &resp)
	return resp.Diagnostics
}

func assertFlexRuntimeVersionWarning(t *testing.T, diagnostics diag.Diagnostics, expected string) {
	t.Helper()

	if len(diagnostics) != 1 || diagnostics.HasError() {
		t.Fatalf("expected exactly one warning and no errors, got %#v", diagnostics)
	}
	if got := diagnostics[0]; got.Severity != diag.Warning || got.Summary != expected || got.Detail != "" || !got.AttributePath.Equals(cty.GetAttrPath("runtime_version")) {
		t.Fatalf("expected warning %q on runtime_version, got %#v", expected, got)
	}
}

func fixedClock(now time.Time) func() time.Time {
	return func() time.Time {
		return now
	}
}
