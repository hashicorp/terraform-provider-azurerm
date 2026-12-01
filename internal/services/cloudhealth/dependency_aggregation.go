// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-cty/cty"
)

const (
	dependencyDegradedThresholdPath          = "signal_group.0.dependency.0.degraded_threshold"
	dependencyDegradedThresholdConfiguredKey = "dependency_degraded_threshold_configured"
)

// validateDependencyRawConfig rejects the `dependency` combinations the service refuses, so the
// operator sees the problem at plan time instead of after a round trip.
//
// Unlike the `evaluation_rule` guard, this one is a usability improvement rather than a correctness
// fix: the service already fails these payloads loudly and names the offending property, so nothing
// is silently dropped and no perpetual diff is possible. It exists because a plan-time refusal is
// cheaper than a failed apply, not because the API is permissive here.
//
// The two constraints are complementary:
//
//	WorstOf / BestOf            -> `unit`, `unhealthy_threshold` and `degraded_threshold` are refused
//	MinHealthy / MaxNotHealthy -> `unit` and `unhealthy_threshold` are required
//
// `degraded_threshold` stays optional in every mode; the swagger describes it as the absence of a
// degraded state rather than a required companion of `unhealthy_threshold`.
//
// Terraform runs only the `unhealthy_threshold` part of this check while it validates the
// configuration, through validateDependencyUnhealthyThresholdRawConfig. This function runs again at
// plan time against the configuration that is left after `ignore_changes`, and it alone checks `unit`
// and `degraded_threshold`.
func validateDependencyRawConfig(input cty.Value) error {
	return walkRawConfigBlocks(input, map[string]func(cty.Value) error{
		"dependency": validateDependencyBlock(validateDependencyAggregation),
	})
}

// validateDependencyUnhealthyThresholdRawConfig checks that `unhealthy_threshold` is set exactly when
// `aggregation_type` is a counting aggregation, and counts an explicit zero as set. It leaves `unit`
// and `degraded_threshold` to validateDependencyRawConfig. Like that function, it does nothing while
// `aggregation_type` is unknown. It also does not refuse an unknown `unhealthy_threshold` under `WorstOf`
// or `BestOf`, because Terraform validates before it can resolve every value and this one may still
// turn out null.
func validateDependencyUnhealthyThresholdRawConfig(input cty.Value) error {
	return walkRawConfigBlocks(input, map[string]func(cty.Value) error{
		"dependency": validateDependencyBlock(validateDependencyUnhealthyThreshold),
	})
}

func validateDependencyBlock(validate func(cty.Value) error) func(cty.Value) error {
	return func(input cty.Value) error {
		if input.IsNull() || !input.IsKnown() || input.LengthInt() == 0 {
			return nil
		}

		for _, dependency := range input.AsValueSlice() {
			if err := validate(dependency); err != nil {
				return err
			}
		}

		return nil
	}
}

func validateDependencyAggregation(input cty.Value) error {
	aggregationType, known := dependencyAggregationType(input)
	if !known {
		return nil
	}

	return validateAggregationThresholds(input, "signal_group.dependency", aggregationType)
}

func validateDependencyUnhealthyThreshold(input cty.Value) error {
	aggregationType, known := dependencyAggregationType(input)
	if !known {
		return nil
	}

	return validateAggregationThreshold(input, "signal_group.dependency", aggregationType, "unhealthy_threshold", true)
}

// dependencyAggregationType returns false until the block has a known aggregation type, because no
// rule applies before then.
func dependencyAggregationType(input cty.Value) (entities.AggregationType, bool) {
	if input.IsNull() || !input.IsKnown() || !input.Type().IsObjectType() {
		return "", false
	}

	aggregationType := input.GetAttr("aggregation_type")
	if aggregationType.IsNull() || !aggregationType.IsKnown() {
		return "", false
	}

	return entities.AggregationType(aggregationType.AsString()), true
}

func validateAggregationThresholds(input cty.Value, path string, aggregationType entities.AggregationType) error {
	for _, name := range []string{"unit", "unhealthy_threshold", "degraded_threshold"} {
		if err := validateAggregationThreshold(input, path, aggregationType, name, false); err != nil {
			return err
		}
	}

	return nil
}

// validateAggregationThreshold checks one field of a block. See isForbiddenFieldSet for deferUnknown.
func validateAggregationThreshold(input cty.Value, path string, aggregationType entities.AggregationType, name string, deferUnknown bool) error {
	// An unknown value is still a value the user asked to send, so only an explicit null counts as
	// "not configured". The threshold fields are `TypeFloat`, so this distinction survives only in
	// the raw configuration - a decoded `0` could mean either.
	configured := input.Type().HasAttribute(name) && !input.GetAttr(name).IsNull()

	switch aggregationType {
	case entities.AggregationTypeWorstOf, entities.AggregationTypeBestOf:
		if isForbiddenFieldSet(input, name, deferUnknown) {
			return fmt.Errorf("`%s` cannot be set in `%s` when `aggregation_type` is `%s` - thresholds and units only apply to the counting aggregations `%s` and `%s`", name, path, aggregationType, entities.AggregationTypeMinHealthy, entities.AggregationTypeMaxNotHealthy)
		}
	case entities.AggregationTypeMinHealthy, entities.AggregationTypeMaxNotHealthy:
		// `degraded_threshold` stays optional: leaving it out means there is no degraded state.
		if !configured && name != "degraded_threshold" {
			return fmt.Errorf("`%s` must be set in `%s` when `aggregation_type` is `%s`", name, path, aggregationType)
		}
	}

	return nil
}

func dependencyDegradedThresholdConfigured(rawConfig cty.Value) bool {
	// Both enclosing blocks are singletons.
	return !entityNumericInput(rawConfig, dependencyDegradedThresholdPath).IsNull()
}
