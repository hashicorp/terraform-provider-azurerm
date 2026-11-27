// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"maps"
	"reflect"
	"testing"
	"time"
)

func TestPowerShellVersionEndOfLife(t *testing.T) {
	now := func() time.Time { return time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		version string
		name    string
		date    string
	}{
		{"7", "7.0", "December 03 2022"},
		{"7.0", "7.0", "December 03 2022"},
		{"7.2", "7.2", "November 08 2024"},
		{"7.4", "7.4", "November 10 2026"},
	}
	for _, tc := range cases {
		for os, linux := range map[string]bool{"windows": false, "linux": true} {
			t.Run(tc.version+"/"+os, func(t *testing.T) {
				expected := "Use PowerShell 7.6 as PowerShell " + tc.name + " has reached end-of-life on " + tc.date + " and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade."
				if linux {
					expected += " PowerShell 7.6 isn't available on Linux Consumption plans; migrate those apps to Flex Consumption."
				}
				warnings, errors := PowerShellVersionEndOfLife(linux, now)(tc.version, "powershell_core_version")
				if len(errors) != 0 || !reflect.DeepEqual(warnings, []string{expected}) {
					t.Fatalf("expected one warning %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
				}
			})
		}
	}
}

func TestPowerShellVersionEndOfLifeBoundaries(t *testing.T) {
	cases := []struct {
		name    string
		version string
		now     string
		warn    bool
	}{
		{"supported", "7.6", "2027-01-01T00:00:00Z", false},
		{"end of life equality", "7.6", "2028-11-14T00:00:00Z", true},
		{"after end of life", "7.6", "2028-11-15T00:00:00Z", true},
		{"UTC instant before local date", "7.6", "2028-11-14T01:00:00+02:00", false},
		{"UTC instant after local date", "7.6", "2028-11-13T23:00:00-02:00", true},
		{"future unknown version", "7.8", "2030-01-01T00:00:00Z", false},
		{"empty", "", "2027-01-01T00:00:00Z", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			warnings, errors := PowerShellVersionEndOfLife(false, func() time.Time { return now })(tc.version, "powershell_core_version")
			var expected []string
			if tc.warn {
				expected = []string{"PowerShell 7.6 has reached end-of-life on November 14 2028 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade."}
			}
			if len(errors) != 0 || !reflect.DeepEqual(warnings, expected) {
				t.Fatalf("expected warnings %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
			}
		})
	}
}

func TestPowerShellVersionEndOfLifeRecommendation(t *testing.T) {
	dates := maps.Clone(powerShellEndOfLifeDates)
	dates["7.8"] = time.Date(2030, time.November, 1, 0, 0, 0, 0, time.UTC)
	dates["7.10"] = time.Date(2032, time.November, 1, 0, 0, 0, 0, time.UTC)
	// A newer but retired release must not be recommended.
	dates["8.0"] = time.Date(2028, time.November, 15, 0, 0, 0, 0, time.UTC)
	now := func() time.Time { return time.Date(2028, time.November, 15, 0, 0, 0, 0, time.UTC) }
	warnings, errors := powerShellVersionEndOfLife(false, now, dates)("7.6", "powershell_core_version")
	expected := "Use PowerShell 7.10 as PowerShell 7.6 has reached end-of-life on November 14 2028 and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade."
	if len(errors) != 0 || !reflect.DeepEqual(warnings, []string{expected}) {
		t.Fatalf("expected one warning %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
	}
}
