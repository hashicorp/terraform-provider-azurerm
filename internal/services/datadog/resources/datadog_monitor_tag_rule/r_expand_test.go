// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package datadog_monitor_tag_rule

import "testing"

// This is a regression test for a panic: an empty `metric {}` block is passed to
// expandMetricRules as a single nil element, which the length-only guard did not
// catch, so the type assertion on input[0] panicked and crashed the provider plugin.
// It cannot be expressed as an acceptance test without a real Datadog monitor, and
// the expected result (no metric filtering) is a pure function of the input.
func TestExpandMetricRules_emptyMetricBlockDoesNotPanic(t *testing.T) {
	result := expandMetricRules([]any{nil})

	if result != nil {
		t.Fatalf("expected nil MetricRules for an empty metric block, got %+v", *result)
	}
}
