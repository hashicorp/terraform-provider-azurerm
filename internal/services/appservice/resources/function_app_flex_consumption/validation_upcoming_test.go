// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package function_app_flex_consumption

import (
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
)

func TestPowerShellRuntimeVersionEndOfLifeUpcoming(t *testing.T) {
	sixMonthsBeforeEndOfLife := time.Date(2028, time.May, 14, 0, 0, 0, 0, time.UTC)
	if diagnostics := validateFlexRuntime(t, sixMonthsBeforeEndOfLife, cty.StringVal("powershell"), cty.StringVal("7.6")); len(diagnostics) != 0 {
		t.Fatalf("expected no diagnostics six months before end of life, got %#v", diagnostics)
	}

	for name, tc := range map[string]struct {
		now      time.Time
		version  string
		expected string
	}{
		"latest version inside six month window": {
			now:      sixMonthsBeforeEndOfLife.Add(time.Nanosecond),
			version:  "7.6",
			expected: "PowerShell 7.6 will reach end-of-life on November 14 2028 and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		},
		"older version inside six month window": {
			now:      time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC),
			version:  "7.4",
			expected: "Use PowerShell 7.6 as PowerShell 7.4 will reach end-of-life on November 10 2026 and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			assertFlexRuntimeVersionWarning(t, validateFlexRuntime(t, tc.now, cty.StringVal("powershell"), cty.StringVal(tc.version)), tc.expected)
		})
	}
}
