// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func TestFunctionAppStackPowerShellValidation(t *testing.T) {
	now := func() time.Time { return time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC) }
	for name, stack := range map[string]*pluginsdk.Schema{
		"linux app and slot":   linuxFunctionAppStackSchema(now),
		"windows app and slot": windowsFunctionAppStackSchema(now),
	} {
		t.Run(name, func(t *testing.T) {
			resource := &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"site_config": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MinItems: 1,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
							"application_stack": stack,
						}},
					},
				},
			}
			for _, version := range []string{"7", "7.2", "7.4", "7.6", "7.0", "7.8"} {
				t.Run(version, func(t *testing.T) {
					config := terraform.NewResourceConfigRaw(map[string]any{
						"site_config": []any{map[string]any{
							"application_stack": []any{map[string]any{"powershell_core_version": version}},
						}},
					})
					diagnostics := resource.Validate(config)
					if version == "7.0" || version == "7.8" {
						if !diagnostics.HasError() {
							t.Fatalf("%s must still be rejected: %v", version, diagnostics)
						}
						return
					}
					if version == "7.6" {
						if len(diagnostics) != 0 {
							t.Fatalf("expected no diagnostics for supported version, got %v", diagnostics)
						}
						return
					}
					path := cty.GetAttrPath("site_config").IndexInt(0).GetAttr("application_stack").IndexInt(0).GetAttr("powershell_core_version")
					if len(diagnostics) != 1 || diagnostics[0].Severity != diag.Warning || !reflect.DeepEqual(diagnostics[0].AttributePath, path) {
						t.Fatalf("expected one attribute warning for a new app, got %#v", diagnostics)
					}

					data := schema.TestResourceDataRaw(t, resource.Schema, config.Raw)
					data.SetId("existing-function")
					state := data.State()
					reloaded := resource.Data(state)
					if got := reloaded.Get("site_config.0.application_stack.0.powershell_core_version"); got != version {
						t.Fatalf("expected stored version %q, got %v", version, got)
					}
					if !reflect.DeepEqual(reloaded.State().Attributes, state.Attributes) {
						t.Fatal("reading the stored configuration changed state")
					}
					diff, err := resource.SimpleDiff(context.Background(), state, config, nil)
					if err != nil {
						t.Fatal(err)
					}
					if !diff.Empty() {
						t.Fatalf("expected no changes to existing configuration, got %v", diff)
					}
				})
			}
			t.Run("other language", func(t *testing.T) {
				config := terraform.NewResourceConfigRaw(map[string]any{
					"site_config": []any{map[string]any{
						"application_stack": []any{map[string]any{"java_version": "11"}},
					}},
				})
				if diagnostics := resource.Validate(config); len(diagnostics) != 0 {
					t.Fatalf("other languages must not produce PowerShell diagnostics: %v", diagnostics)
				}
			})
			for _, field := range []string{"java_version", "powershell_core_version"} {
				t.Run("unknown "+field, func(t *testing.T) {
					configSchema := resource.CoreConfigSchema()
					value, err := configSchema.CoerceValue(cty.ObjectVal(map[string]cty.Value{
						"site_config": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
							"application_stack": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
								field: cty.UnknownVal(cty.String),
							})}),
						})}),
					}))
					if err != nil {
						t.Fatal(err)
					}
					if diagnostics := resource.Validate(terraform.NewResourceConfigShimmed(value, configSchema)); len(diagnostics) != 0 {
						t.Fatalf("unknown values must not produce diagnostics: %v", diagnostics)
					}
				})
			}
		})
	}
}
