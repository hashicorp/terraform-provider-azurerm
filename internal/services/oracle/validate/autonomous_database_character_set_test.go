// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate_test

import (
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func TestAutonomousDatabaseCharacterSets(t *testing.T) {
	tests := []struct {
		name     string
		validate pluginsdk.SchemaValidateFunc
		valid    []string
		invalid  []any
	}{
		{
			name:     "character_set",
			validate: validate.AutonomousDatabaseCharacterSet,
			valid:    []string{"AL32UTF8", "UTF8", "WE8MSWIN1252", "US7ASCII", "JA16SJIS", "ZHT32TRIS"},
			invalid:  []any{"", "INVALID", "AL16UTF16", "al32utf8", " AL32UTF8", "AL32UTF8 ", 42},
		},
		{
			name:     "national_character_set",
			validate: validate.AutonomousDatabaseNationalCharacterSet,
			valid:    []string{"AL16UTF16", "UTF8"},
			invalid:  []any{"", "INVALID", "AL32UTF8", "WE8MSWIN1252", "al16utf16", " AL16UTF16", "AL16UTF16 ", 42},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, value := range test.valid {
				if _, errors := test.validate(value, test.name); len(errors) != 0 {
					t.Errorf("expected %q to be valid: %v", value, errors)
				}
			}
			for _, value := range test.invalid {
				if _, errors := test.validate(value, test.name); len(errors) == 0 {
					t.Errorf("expected %#v to be rejected", value)
				}
			}
		})
	}
}
