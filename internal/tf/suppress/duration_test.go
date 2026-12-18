// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package suppress

import "testing"

func TestISO8601Duration(t *testing.T) {
	cases := []struct {
		Name     string
		Old      string
		New      string
		Suppress bool
	}{
		{Name: "identical", Old: "PT1M", New: "PT1M", Suppress: true},
		{Name: "short and full form", Old: "PT3M", New: "P0DT0H3M0S", Suppress: true},
		{Name: "seconds and minutes", Old: "PT1M", New: "PT60S", Suppress: true},
		{Name: "mixed units", Old: "PT1M30S", New: "PT90S", Suppress: true},
		{Name: "day and hours", Old: "P1D", New: "PT24H", Suppress: true},
		{Name: "week and days", Old: "P1W", New: "P7D", Suppress: true},
		{Name: "trailing zeros", Old: "PT0.5S", New: "PT0.500S", Suppress: true},
		{Name: "maximum value", Old: "P10675199DT2H48M5.4775807S", New: "P10675199DT2H48M5.4775807S", Suppress: true},
		{Name: "different minutes", Old: "PT1M", New: "PT2M", Suppress: false},
		{Name: "one second apart", Old: "PT1M", New: "PT61S", Suppress: false},
		{Name: "day and 23 hours", Old: "P1D", New: "PT23H", Suppress: false},
		{Name: "month is not 30 days", Old: "P1M", New: "P30D", Suppress: false},
		{Name: "empty and set", Old: "", New: "PT1M", Suppress: false},
		{Name: "not a duration", Old: "PT1M", New: "one minute", Suppress: false},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if ISO8601Duration("test_property", tc.Old, tc.New, nil) != tc.Suppress {
				t.Fatalf("expected ISO8601Duration to return %t for %q and %q", tc.Suppress, tc.Old, tc.New)
			}
		})
	}
}
