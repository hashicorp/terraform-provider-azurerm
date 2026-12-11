// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// This tests provider-owned length validation against UTF-16 boundaries, which
// differ from both UTF-8 byte lengths and Unicode code-point counts.
func TestStringUTF16LenBetween(t *testing.T) {
	cases := map[string]struct {
		Value                  any
		ExpectValidationErrors bool
	}{
		"reject empty": {
			Value:                  "",
			ExpectValidationErrors: true,
		},
		"accept minimum length": {
			Value: "a",
		},
		"accept ASCII boundary": {
			Value: strings.Repeat("a", 256),
		},
		"reject ASCII beyond boundary": {
			Value:                  strings.Repeat("a", 257),
			ExpectValidationErrors: true,
		},
		"accept multibyte BMP boundary": {
			Value: strings.Repeat("\uff02", 256),
		},
		"reject multibyte BMP beyond boundary": {
			Value:                  strings.Repeat("\uff02", 257),
			ExpectValidationErrors: true,
		},
		"accept supplementary boundary": {
			Value: strings.Repeat("\U0001f600", 128),
		},
		"reject supplementary beyond boundary": {
			Value:                  strings.Repeat("\U0001f600", 129),
			ExpectValidationErrors: true,
		},
		"accept mixed boundary": {
			Value: strings.Repeat("a", 254) + "\U0001f600",
		},
		"reject mixed beyond boundary": {
			Value:                  strings.Repeat("a", 255) + "\U0001f600",
			ExpectValidationErrors: true,
		},
		"accept newline": {
			Value: "\n",
		},
		"reject non-string": {
			Value:                  123,
			ExpectValidationErrors: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, errors := StringUTF16LenBetween(1, 256)(tc.Value, "match_values")
			if (len(errors) > 0) != tc.ExpectValidationErrors {
				t.Fatalf("expected validation errors %t, got %v", tc.ExpectValidationErrors, errors)
			}
		})
	}
}

func TestValidateFloatInSlice(t *testing.T) {
	cases := map[string]struct {
		Value                  any
		ValidateFunc           pluginsdk.SchemaValidateFunc
		ExpectValidationErrors bool
	}{
		"accept valid value": {
			Value:                  1.5,
			ValidateFunc:           FloatInSlice([]float64{1.0, 1.5, 2.0}),
			ExpectValidationErrors: false,
		},
		"accept valid negative value ": {
			Value:                  -1.0,
			ValidateFunc:           FloatInSlice([]float64{-1.0, 2.0}),
			ExpectValidationErrors: false,
		},
		"accept zero": {
			Value:                  0.0,
			ValidateFunc:           FloatInSlice([]float64{0.0, 2.0}),
			ExpectValidationErrors: false,
		},
		"reject out of range value": {
			Value:                  -1.0,
			ValidateFunc:           FloatInSlice([]float64{0.0, 2.0}),
			ExpectValidationErrors: true,
		},
		"reject incorrectly typed value": {
			Value:                  1,
			ValidateFunc:           FloatInSlice([]float64{0, 1, 2}),
			ExpectValidationErrors: true,
		},
	}

	for tn, tc := range cases {
		_, errors := tc.ValidateFunc(tc.Value, tn)
		if len(errors) > 0 && !tc.ExpectValidationErrors {
			t.Errorf("%s: unexpected errors %s", tn, errors)
		} else if len(errors) == 0 && tc.ExpectValidationErrors {
			t.Errorf("%s: expected errors but got none", tn)
		}
	}
}

func TestValidateStringInEnumSlice(t *testing.T) {
	type testEnum string
	const (
		testEnumOne testEnum = "One"
		testEnumTwo testEnum = "Two"
	)

	cases := map[string]struct {
		Value                  any
		ValidateFunc           pluginsdk.SchemaValidateFunc
		ExpectValidationErrors bool
	}{
		"accept valid value": {
			Value:                  "One",
			ValidateFunc:           StringInEnumSlice([]testEnum{testEnumOne, testEnumTwo}, false),
			ExpectValidationErrors: false,
		},
		"reject different case when ignoreCase is false": {
			Value:                  "one",
			ValidateFunc:           StringInEnumSlice([]testEnum{testEnumOne, testEnumTwo}, false),
			ExpectValidationErrors: true,
		},
		"accept different case when ignoreCase is true": {
			Value:                  "one",
			ValidateFunc:           StringInEnumSlice([]testEnum{testEnumOne, testEnumTwo}, true),
			ExpectValidationErrors: false,
		},
		"reject value not in enum": {
			Value:                  "Three",
			ValidateFunc:           StringInEnumSlice([]testEnum{testEnumOne, testEnumTwo}, false),
			ExpectValidationErrors: true,
		},
	}

	for tn, tc := range cases {
		_, errors := tc.ValidateFunc(tc.Value, tn)
		if len(errors) > 0 && !tc.ExpectValidationErrors {
			t.Errorf("%s: unexpected errors %s", tn, errors)
		} else if len(errors) == 0 && tc.ExpectValidationErrors {
			t.Errorf("%s: expected errors but got none", tn)
		}
	}
}
