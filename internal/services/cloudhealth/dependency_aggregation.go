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

// validateDependencyRawConfig fails invalid `dependency` threshold combinations at plan time
// instead of waiting for Azure to reject them on apply.
func validateDependencyRawConfig(input cty.Value) error {
	return walkRawConfigBlocks(input, map[string]func(cty.Value) error{
		"dependency": validateDependencyBlock(validateDependencyAggregation),
	})
}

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

func validateAggregationThreshold(input cty.Value, path string, aggregationType entities.AggregationType, name string, deferUnknown bool) error {
	configured := input.Type().HasAttribute(name) && !input.GetAttr(name).IsNull()

	switch aggregationType {
	case entities.AggregationTypeWorstOf, entities.AggregationTypeBestOf:
		if isForbiddenFieldSet(input, name, deferUnknown) {
			return fmt.Errorf("`%s` cannot be set in `%s` when `aggregation_type` is `%s` - thresholds and units only apply to the counting aggregations `%s` and `%s`", name, path, aggregationType, entities.AggregationTypeMinHealthy, entities.AggregationTypeMaxNotHealthy)
		}
	case entities.AggregationTypeMinHealthy, entities.AggregationTypeMaxNotHealthy:
		if !configured && name != "degraded_threshold" {
			return fmt.Errorf("`%s` must be set in `%s` when `aggregation_type` is `%s`", name, path, aggregationType)
		}
	}

	return nil
}

func dependencyDegradedThresholdConfigured(rawConfig cty.Value) bool {
	return !entityNumericInput(rawConfig, dependencyDegradedThresholdPath).IsNull()
}
