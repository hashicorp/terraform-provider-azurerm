// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_diagnostic_setting

import "testing"

// This test exists because the Event Hub authorization rule ID returned by the API can be either a Namespace level
// rule or an Event Hub level rule, and the Read function previously only parsed the Namespace level form, which
// caused the Read to fail for Event Hub level rules. The acceptance tests cover the full CRUD lifecycle against Azure,
// but this narrow check of the ID normalisation runs without any Azure resources.
func TestFlattenEventhubAuthorizationRuleId(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "namespace level authorization rule",
			input: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example/providers/Microsoft.EventHub/namespaces/example/authorizationRules/diagnostic",
		},
		{
			name:  "event hub level authorization rule",
			input: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example/providers/Microsoft.EventHub/namespaces/example/eventhubs/example/authorizationRules/diagnostic",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := flattenEventhubAuthorizationRuleId(tc.input)
			if err != nil {
				t.Fatalf("expected no error but got: %+v", err)
			}

			if actual != tc.input {
				t.Fatalf("expected %q but got %q", tc.input, actual)
			}
		})
	}
}
