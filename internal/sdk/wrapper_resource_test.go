// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type wrapperTestModel struct {
	Name string `tfschema:"name"`
}

type wrapperTestResource struct{}

func (wrapperTestResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},
	}
}

func (wrapperTestResource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (wrapperTestResource) ModelObject() any {
	return &wrapperTestModel{}
}

func (wrapperTestResource) ResourceType() string {
	return "azurerm_wrapper_test"
}

func (wrapperTestResource) Create() ResourceFunc {
	return wrapperTestResourceFunc()
}

func (wrapperTestResource) Read() ResourceFunc {
	return wrapperTestResourceFunc()
}

func (wrapperTestResource) Delete() ResourceFunc {
	return wrapperTestResourceFunc()
}

func (wrapperTestResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return func(any, string) ([]string, []error) {
		return nil, nil
	}
}

func wrapperTestResourceFunc() ResourceFunc {
	return ResourceFunc{
		Func: func(context.Context, ResourceMetaData) error {
			return nil
		},
		Timeout: time.Minute,
	}
}

type wrapperTestResourceWithConfigValidation struct {
	wrapperTestResource
}

var _ ResourceWithConfigValidation = wrapperTestResourceWithConfigValidation{}

func (wrapperTestResourceWithConfigValidation) ValidateRawResourceConfig() []schema.ValidateRawResourceConfigFunc {
	return []schema.ValidateRawResourceConfigFunc{
		func(_ context.Context, _ schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
			resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "raw config validated",
			})
		},
	}
}

func TestResourceWrapperConfigValidation(t *testing.T) {
	notOptedIn := wrapperTestResourceForTest(t, wrapperTestResource{})
	if notOptedIn.ValidateRawResourceConfigFuncs != nil {
		t.Fatalf("expected no raw config validation funcs for a resource which does not opt in, got %d", len(notOptedIn.ValidateRawResourceConfigFuncs))
	}

	optedIn := wrapperTestResourceForTest(t, wrapperTestResourceWithConfigValidation{})
	if len(optedIn.ValidateRawResourceConfigFuncs) != 1 {
		t.Fatalf("expected 1 raw config validation func, got %d", len(optedIn.ValidateRawResourceConfigFuncs))
	}

	resp := schema.ValidateResourceConfigFuncResponse{}
	optedIn.ValidateRawResourceConfigFuncs[0](t.Context(), schema.ValidateResourceConfigFuncRequest{}, &resp)
	if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Severity != diag.Warning || resp.Diagnostics[0].Summary != "raw config validated" {
		t.Fatalf("expected the opted-in validation func to be wired, got %+v", resp.Diagnostics)
	}

	if !reflect.DeepEqual(notOptedIn.Schema, optedIn.Schema) || !reflect.DeepEqual(notOptedIn.Timeouts, optedIn.Timeouts) {
		t.Fatalf("expected opting in to only add raw config validation")
	}

	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"azurerm_wrapper_test":        notOptedIn,
			"azurerm_wrapper_test_opt_in": optedIn,
		},
	}
	if err := provider.InternalValidate(); err != nil {
		t.Fatalf("expected wrapped resources to pass provider validation: %+v", err)
	}
}

func wrapperTestResourceForTest(t *testing.T, resource Resource) *schema.Resource {
	t.Helper()

	wrapper := NewResourceWrapper(resource)
	wrapped, err := wrapper.Resource()
	if err != nil {
		t.Fatalf("wrapping resource: %+v", err)
	}
	return wrapped
}
