// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"testing"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-cty/cty"
)

// TestThresholdRuleConfiguredPresence checks validateThresholdRuleRawConfig for each state, operator,
// and null, 0, or unknown threshold value. Other tests do not check all these inputs.
// This test makes sure that 0 is different from null.
func TestThresholdRuleConfiguredPresence(t *testing.T) {
	for _, state := range []string{"unhealthy", "degraded"} {
		for _, operator := range entities.PossibleValuesForSignalOperator() {
			for _, threshold := range []cty.Value{cty.NullVal(cty.Number), cty.NumberIntVal(0), cty.NumberIntVal(7), cty.UnknownVal(cty.Number)} {
				t.Run(state+"/"+operator+"/"+threshold.GoString(), func(t *testing.T) {
					input := cty.ObjectVal(map[string]cty.Value{"operator": cty.StringVal(operator), "threshold": threshold, "sensitivity": cty.NullVal(cty.String)})
					err := validateThresholdRuleRawConfig(input, state)
					expectedError := threshold.IsNull()
					if operator == string(entities.SignalOperatorDynamic) {
						expectedError = state == "degraded" || !threshold.IsNull()
					}
					if (err != nil) != expectedError {
						t.Fatalf("expected error=%t, got %v", expectedError, err)
					}
				})
			}
		}
	}
	for _, threshold := range []cty.Value{cty.NullVal(cty.Number), cty.NumberIntVal(0), cty.UnknownVal(cty.Number)} {
		t.Run("unknown operator/"+threshold.GoString(), func(t *testing.T) {
			if err := validateThresholdRuleRawConfig(cty.ObjectVal(map[string]cty.Value{"operator": cty.UnknownVal(cty.String), "threshold": threshold, "sensitivity": cty.StringVal("Medium")}), "unhealthy"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
