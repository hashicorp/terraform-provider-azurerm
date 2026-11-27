// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"maps"
	"reflect"
	"testing"
	"time"
)

func TestPowerShellVersionEndOfLifeUpcoming(t *testing.T) {
	const upcoming76 = "PowerShell 7.6 will reach end-of-life on November 14 2028 and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade."
	cases := []struct {
		name     string
		version  string
		now      string
		expected string
	}{
		{"before window", "7.6", "2028-05-13T23:59:59Z", ""},
		{"exactly six months", "7.6", "2028-05-14T00:00:00Z", ""},
		{"inside window", "7.6", "2028-05-14T00:00:00.000000001Z", upcoming76},
		{"before end of life", "7.6", "2028-11-13T23:59:59Z", upcoming76},
		{"UTC instant before local date", "7.6", "2028-11-14T01:00:00+02:00", upcoming76},
		{"UTC before six month window", "7.6", "2028-05-14T01:00:00+02:00", ""},
		{"UTC inside six month window", "7.6", "2028-05-13T23:00:00-02:00", upcoming76},
		{"unknown version", "7.8", "2028-07-01T00:00:00Z", ""},
		{"newer supported recommendation", "7.4", "2026-05-10T12:00:00Z", "Use PowerShell 7.6 as PowerShell 7.4 will reach end-of-life on November 10 2026 and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade."},
	}
	for _, tc := range cases {
		for os, linux := range map[string]bool{"windows": false, "linux": true} {
			t.Run(tc.name+"/"+os, func(t *testing.T) {
				now, err := time.Parse(time.RFC3339Nano, tc.now)
				if err != nil {
					t.Fatal(err)
				}
				warnings, errors := PowerShellVersionEndOfLife(linux, func() time.Time { return now })(tc.version, "powershell_core_version")
				var expected []string
				if tc.expected != "" {
					expected = []string{tc.expected}
				}
				if len(errors) != 0 || !reflect.DeepEqual(warnings, expected) {
					t.Fatalf("expected warnings %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
				}
			})
		}
	}
}

func TestPowerShellVersionEndOfLifeUpcomingClampsMonthEnd(t *testing.T) {
	cases := []struct {
		name string
		now  string
		eol  string
		warn bool
	}{
		{"common year equality", "2028-08-31T00:00:00Z", "2029-02-28T00:00:00Z", false},
		{"common year inside window", "2028-08-31T12:00:00Z", "2029-02-28T00:00:00Z", true},
		{"common year outside window", "2028-08-31T12:00:00Z", "2029-03-01T00:00:00Z", false},
		{"leap year equality", "2027-08-31T00:00:00Z", "2028-02-29T00:00:00Z", false},
		{"leap year inside window", "2027-08-31T12:00:00Z", "2028-02-29T00:00:00Z", true},
		{"leap year outside window", "2027-08-31T12:00:00Z", "2028-03-01T00:00:00Z", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			eol, err := time.Parse(time.RFC3339, tc.eol)
			if err != nil {
				t.Fatal(err)
			}
			dates := maps.Clone(powerShellEndOfLifeDates)
			dates["7.6"] = eol
			warnings, errors := powerShellVersionEndOfLife(false, func() time.Time { return now }, dates)("7.6", "powershell_core_version")
			var expected []string
			if tc.warn {
				expected = []string{"PowerShell 7.6 will reach end-of-life on " + eol.Format("January 02 2006") + " and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade."}
			}
			if len(errors) != 0 || !reflect.DeepEqual(warnings, expected) {
				t.Fatalf("expected warnings %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
			}
		})
	}
}

func TestPowerShellVersionEndOfLifeUpcomingRecommendation(t *testing.T) {
	dates := maps.Clone(powerShellEndOfLifeDates)
	dates["7.8"] = time.Date(2030, time.November, 1, 0, 0, 0, 0, time.UTC)
	now := func() time.Time { return time.Date(2028, time.July, 1, 0, 0, 0, 0, time.UTC) }
	warnings, errors := powerShellVersionEndOfLife(false, now, dates)("7.6", "powershell_core_version")
	expected := "Use PowerShell 7.8 as PowerShell 7.6 will reach end-of-life on November 14 2028 and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade."
	if len(errors) != 0 || !reflect.DeepEqual(warnings, []string{expected}) {
		t.Fatalf("expected one warning %q and no errors, got warnings %q and errors %v", expected, warnings, errors)
	}
}
