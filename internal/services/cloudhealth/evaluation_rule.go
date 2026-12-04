// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type EvaluationRuleModel struct {
	Unhealthy []ThresholdRuleModel `tfschema:"unhealthy"`
	Degraded  []ThresholdRuleModel `tfschema:"degraded"`
}

type ThresholdRuleModel struct {
	Operator    string  `tfschema:"operator"`
	Threshold   float64 `tfschema:"threshold"`
	Sensitivity string  `tfschema:"sensitivity"`
}

func evaluationRuleSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"unhealthy": thresholdRuleSchema(true),
				"degraded":  thresholdRuleSchema(false),
			},
		},
	}
}

func instanceEvaluationRuleSchema() *pluginsdk.Schema {
	schema := evaluationRuleSchema()
	schema.Required, schema.Optional = false, true
	return schema
}

func thresholdRuleSchema(required bool) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: required,
		Optional: !required,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"operator": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(entities.PossibleValuesForSignalOperator(), false),
				},

				"threshold": {
					Type:     pluginsdk.TypeFloat,
					Optional: true,
				},

				"sensitivity": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(entities.PossibleValuesForDynamicThresholdSensitivity(), false),
				},
			},
		},
	}
}

func expandEvaluationRule(input []EvaluationRuleModel) *entities.EvaluationRule {
	if len(input) == 0 {
		return nil
	}

	rules := input[0]
	output := entities.EvaluationRule{}

	if len(rules.Unhealthy) > 0 {
		output.UnhealthyRule = expandThresholdRule(rules.Unhealthy[0])
	}

	if len(rules.Degraded) > 0 {
		degraded := expandThresholdRule(rules.Degraded[0])
		output.DegradedRule = &degraded
	}

	return &output
}

func expandThresholdRule(input ThresholdRuleModel) entities.ThresholdRuleV2 {
	output := entities.ThresholdRuleV2{
		Operator: entities.SignalOperator(input.Operator),
	}

	// Forward everything that the user configured, even if it does not match the operator. Azure
	// rejects mismatches by name, which fails loudly on apply instead of dropping values and causing
	// a permanent diff. CustomizeDiff rejects both mismatches at plan time when `operator` is known.
	// This handles the case where `operator` is only known at apply time.
	if input.Sensitivity != "" {
		sensitivity := entities.DynamicThresholdSensitivity(input.Sensitivity)
		output.Sensitivity = &sensitivity
	}

	// `threshold` is a float, so a decoded 0 looks the same as an omitted value. Send 0 only when
	// the operator uses a threshold. CustomizeDiff already rejects `threshold = 0` with `Dynamic`,
	// so a 0 arriving here with `Dynamic` means the field was omitted.
	if output.Operator != entities.SignalOperatorDynamic || input.Threshold != 0 {
		threshold := input.Threshold
		output.Threshold = &threshold
	}

	return output
}

func flattenEvaluationRule(input *entities.EvaluationRule) []EvaluationRuleModel {
	if input == nil {
		return []EvaluationRuleModel{}
	}

	output := EvaluationRuleModel{
		Unhealthy: []ThresholdRuleModel{flattenThresholdRule(input.UnhealthyRule)},
	}

	if input.DegradedRule != nil {
		output.Degraded = []ThresholdRuleModel{flattenThresholdRule(*input.DegradedRule)}
	}

	return []EvaluationRuleModel{output}
}

func flattenThresholdRule(input entities.ThresholdRuleV2) ThresholdRuleModel {
	output := ThresholdRuleModel{
		Operator: string(input.Operator),
	}

	if input.Threshold != nil {
		output.Threshold = *input.Threshold
	}

	if input.Sensitivity != nil {
		output.Sensitivity = string(*input.Sensitivity)
	}

	return output
}

// walkRawConfigBlocks walks nested blocks in raw config because schema-level conflict helpers
// cannot reach inside nested lists, raw config preserves float 0 vs null, and filtering by block
// shape avoids treating a `tags` map key as a block.
func walkRawConfigBlocks(input cty.Value, validators map[string]func(cty.Value) error) error {
	if input.IsNull() || !input.IsKnown() {
		return nil
	}

	switch t := input.Type(); {
	case t.IsObjectType():
		if input.LengthInt() == 0 {
			return nil
		}

		for key, value := range input.AsValueMap() {
			if !isRawConfigBlock(value) {
				continue
			}

			if validator, ok := validators[key]; ok {
				if err := validator(value); err != nil {
					return err
				}
			}

			if err := walkRawConfigBlocks(value, validators); err != nil {
				return err
			}
		}

	case t.IsListType(), t.IsSetType(), t.IsTupleType():
		if input.LengthInt() == 0 {
			return nil
		}

		for _, value := range input.AsValueSlice() {
			if err := walkRawConfigBlocks(value, validators); err != nil {
				return err
			}
		}
	}

	return nil
}

// Terraform models MaxItems: 1 blocks as single-element lists or sets of objects.
func isRawConfigBlock(input cty.Value) bool {
	if input.IsNull() || !input.IsKnown() {
		return false
	}

	switch t := input.Type(); {
	case t.IsListType(), t.IsSetType():
		return t.ElementType().IsObjectType()

	case t.IsTupleType():
		for _, elementType := range t.TupleElementTypes() {
			if !elementType.IsObjectType() {
				return false
			}
		}

		return true
	}

	return false
}

// During Validate (deferUnknown=true), unknown values may still resolve to null at plan time.
func isForbiddenFieldSet(block cty.Value, name string, deferUnknown bool) bool {
	if !block.Type().HasAttribute(name) {
		return false
	}

	value := block.GetAttr(name)

	return !value.IsNull() && (value.IsKnown() || !deferUnknown)
}

// Azure silently drops mismatched `threshold` or `sensitivity` fields, which would cause a
// permanent diff unless rejected before apply.
func validateEvaluationRuleRawConfig(input cty.Value) error {
	return validateEvaluationRules(input, false)
}

func validateEvaluationRules(input cty.Value, deferUnknown bool) error {
	return walkRawConfigBlocks(input, map[string]func(cty.Value) error{
		"evaluation_rule": func(block cty.Value) error {
			return validateEvaluationRuleBlock(block, deferUnknown)
		},
	})
}

func validateEvaluationRuleBlock(input cty.Value, deferUnknown bool) error {
	if input.IsNull() || !input.IsKnown() || input.LengthInt() == 0 {
		return nil
	}

	for _, rule := range input.AsValueSlice() {
		if rule.IsNull() || !rule.IsKnown() || !rule.Type().IsObjectType() {
			continue
		}

		for _, blockName := range []string{"unhealthy", "degraded"} {
			if !rule.Type().HasAttribute(blockName) {
				continue
			}

			block := rule.GetAttr(blockName)
			if block.IsNull() || !block.IsKnown() || block.LengthInt() == 0 {
				continue
			}

			for _, thresholdRule := range block.AsValueSlice() {
				if err := validateThresholdRule(thresholdRule, blockName, deferUnknown); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func validateThresholdRuleRawConfig(input cty.Value, blockName string) error {
	return validateThresholdRule(input, blockName, false)
}

func validateThresholdRule(input cty.Value, blockName string, deferUnknown bool) error {
	if input.IsNull() || !input.IsKnown() || !input.Type().IsObjectType() {
		return nil
	}

	operator := input.GetAttr("operator")
	if operator.IsNull() || !operator.IsKnown() {
		return nil
	}

	isConfigured := func(name string) bool {
		if !input.Type().HasAttribute(name) {
			return false
		}
		return !input.GetAttr(name).IsNull()
	}

	if operator.AsString() == string(entities.SignalOperatorDynamic) {
		if blockName == "degraded" {
			return fmt.Errorf("`Dynamic` is only supported in `evaluation_rule.unhealthy`")
		}
		if isForbiddenFieldSet(input, "threshold", deferUnknown) {
			return fmt.Errorf("`threshold` cannot be set in `evaluation_rule.%s` when `operator` is `%s` - the service derives the threshold itself and only `sensitivity` applies", blockName, entities.SignalOperatorDynamic)
		}

		return nil
	}

	if isForbiddenFieldSet(input, "sensitivity", deferUnknown) {
		return fmt.Errorf("`sensitivity` cannot be set in `evaluation_rule.%s` when `operator` is `%s` - it only applies when `operator` is `%s`", blockName, operator.AsString(), entities.SignalOperatorDynamic)
	}

	if !isConfigured("threshold") {
		return fmt.Errorf("`threshold` must be set in `evaluation_rule.%s` when `operator` is `%s`", blockName, operator.AsString())
	}

	return nil
}

func validateEntityRawConfig(input cty.Value) error {
	validators := map[string]func(cty.Value) error{
		"signal_group": func(block cty.Value) error {
			return validatePopulatedBlock(block, "signal_group", []string{"azure_resource", "azure_log_analytics", "azure_monitor_workspace", "dependency"})
		},
		"alert": func(block cty.Value) error {
			return validatePopulatedBlock(block, "alert", []string{"unhealthy", "degraded"})
		},
	}
	for _, kind := range []string{"azure_resource", "azure_log_analytics", "azure_monitor_workspace"} {
		validators[kind] = func(block cty.Value) error {
			fields := []string{"query_text", "evaluation_rule"}
			if kind == "azure_resource" {
				fields = []string{"metric_namespace", "metric_name", "aggregation_type", "time_grain", "evaluation_rule"}
			}
			for _, group := range block.AsValueSlice() {
				if group.IsNull() || !group.IsKnown() || !group.Type().HasAttribute("signal") {
					continue
				}
				signals := group.GetAttr("signal")
				if signals.IsNull() || !signals.IsKnown() {
					continue
				}
				for _, signal := range signals.AsValueSlice() {
					if signal.IsNull() || !signal.IsKnown() {
						continue
					}
					if signal.Type().HasAttribute("signal_definition_name") && !signal.GetAttr("signal_definition_name").IsNull() {
						continue
					}
					for _, field := range fields {
						if !signal.Type().HasAttribute(field) || signal.GetAttr(field).IsNull() {
							return fmt.Errorf("`signal_group.%s.signal.%s` must be set when `signal_definition_name` is absent", kind, field)
						}
						value := signal.GetAttr(field)
						if value.IsKnown() && value.CanIterateElements() && value.LengthInt() == 0 {
							return fmt.Errorf("`signal_group.%s.signal.%s` must be set when `signal_definition_name` is absent", kind, field)
						}
					}
				}
			}
			return nil
		}
	}
	return walkRawConfigBlocks(input, validators)
}

func validatePopulatedBlock(input cty.Value, name string, children []string) error {
	for _, block := range input.AsValueSlice() {
		if block.IsNull() || !block.IsKnown() {
			continue
		}
		populated := false
		for _, child := range children {
			if !block.Type().HasAttribute(child) {
				continue
			}
			value := block.GetAttr(child)
			if !value.IsNull() && (!value.IsKnown() || value.LengthInt() > 0) {
				populated = true
			}
		}
		if !populated {
			return fmt.Errorf("`%s` must contain at least one of %v", name, children)
		}
	}
	return nil
}
