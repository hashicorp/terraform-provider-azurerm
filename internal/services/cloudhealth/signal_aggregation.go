// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"fmt"
	"slices"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cloudhealth/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

const signalAggregationGroupKey = "signal_aggregation_group"

type SignalAggregationGroupModel struct {
	Name                  string                                    `tfschema:"name"`
	DisplayName           string                                    `tfschema:"display_name"`
	Members               []string                                  `tfschema:"members"`
	AggregationType       string                                    `tfschema:"aggregation_type"`
	Unit                  string                                    `tfschema:"unit"`
	UnhealthyThreshold    *float64                                  `tfschema:"unhealthy_threshold"`
	DegradedThreshold     []SignalAggregationDegradedThresholdModel `tfschema:"degraded_threshold"`
	IgnoreUnknownEnabled  bool                                      `tfschema:"ignore_unknown_enabled"`
	AggregatedHealthState string                                    `tfschema:"aggregated_health_state"`
	UnresolvedMembers     []string                                  `tfschema:"unresolved_members"`
}

type SignalAggregationDegradedThresholdModel struct {
	Value float64 `tfschema:"value"`
}

func signalAggregationGroupSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:       pluginsdk.TypeList,
		ConfigMode: pluginsdk.SchemaConfigModeAttr,
		Optional:   true,
		Computed:   true, // azignore:AZS007 - preserve existing groups when omitted and allow an explicit empty list to clear them
		MaxItems:   20,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.HealthModelChildName,
				},
				"display_name": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(1, 260),
				},
				"members": {
					Type:     pluginsdk.TypeSet,
					Required: true,
					MinItems: 1,
					MaxItems: 50,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validate.HealthModelChildName,
					},
				},
				"aggregation_type": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(entities.AggregationTypeWorstOf),
					ValidateFunc: validation.StringInSlice(entities.PossibleValuesForAggregationType(), false),
				},
				"unit": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(entities.PossibleValuesForAggregationUnit(), false),
				},
				"unhealthy_threshold": {
					Type:         pluginsdk.TypeFloat,
					Optional:     true,
					ValidateFunc: validation.FloatAtLeast(0),
				},
				"degraded_threshold": {
					Type:       pluginsdk.TypeList,
					ConfigMode: pluginsdk.SchemaConfigModeAttr,
					Optional:   true,
					MaxItems:   1,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"value": {
								Type:         pluginsdk.TypeFloat,
								Required:     true,
								ValidateFunc: validation.FloatAtLeast(0),
							},
						},
					},
				},
				"ignore_unknown_enabled": {
					Type:     pluginsdk.TypeBool,
					Optional: true,
					Default:  true,
				},
				"aggregated_health_state": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},
				"unresolved_members": {
					Type:     pluginsdk.TypeSet,
					Computed: true,
					Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},
			},
		},
	}
}

func validateSignalAggregationGroups(rawConfig cty.Value) error {
	groups := signalAggregationAttribute(rawConfig, signalAggregationGroupKey)
	if groups.IsNull() || !groups.IsKnown() {
		return nil
	}

	names := make(map[string]struct{})
	for _, group := range groups.AsValueSlice() {
		if group.IsNull() {
			return fmt.Errorf("`signal_aggregation_group` must not contain null entries")
		}
		if !group.IsKnown() {
			continue
		}
		name := signalAggregationAttribute(group, "name")
		if !name.IsNull() && name.IsKnown() {
			if _, exists := names[name.AsString()]; exists {
				return fmt.Errorf("each `signal_aggregation_group` must have a unique `name`, got %q more than once", name.AsString())
			}
			names[name.AsString()] = struct{}{}
		}

		members := signalAggregationAttribute(group, "members")
		if !members.IsNull() && members.IsKnown() {
			for _, member := range members.AsValueSlice() {
				if member.IsNull() {
					return fmt.Errorf("`signal_aggregation_group.members` must not contain null entries")
				}
			}
		}

		strategy := signalAggregationAttribute(group, "aggregation_type")
		if !strategy.IsKnown() {
			continue
		}
		aggregationType := entities.AggregationTypeWorstOf
		if !strategy.IsNull() {
			aggregationType = entities.AggregationType(strategy.AsString())
		}
		if err := validateAggregationThresholds(withoutEmptyDegradedThreshold(group), "signal_aggregation_group", aggregationType); err != nil {
			return err
		}
	}
	return nil
}

// validateChangedSignalAggregationGroups checks the groups only when the configuration changes them.
func validateChangedSignalAggregationGroups(diff *pluginsdk.ResourceDiff) error {
	rawConfig := diff.GetRawConfig()
	config := signalAggregationAttribute(rawConfig, signalAggregationGroupKey)
	state := signalAggregationAttribute(diff.GetRawState(), signalAggregationGroupKey)
	if config.IsNull() || config.RawEquals(state) {
		// Core copies an ignored collection from state into the configuration
		// it sends for planning, including the provider's computed fields.
		return nil
	}
	return validateSignalAggregationGroups(rawConfig)
}

// The decoder fills an omitted nested number with zero, so `unhealthy_threshold` is sent only for the
// counting aggregations, where validation requires it. `degraded_threshold` is a list, so its presence is native.
func expandSignalAggregationGroups(rawConfig cty.Value, input []SignalAggregationGroupModel) (*[]entities.SignalAggregationGroup, error) {
	groups := signalAggregationAttribute(rawConfig, signalAggregationGroupKey)
	if groups.IsNull() {
		return nil, nil
	}
	if !groups.IsWhollyKnown() {
		return nil, fmt.Errorf("`signal_aggregation_group` contains unknown values")
	}
	if err := validateSignalAggregationGroups(rawConfig); err != nil {
		return nil, err
	}

	result := make([]entities.SignalAggregationGroup, 0, len(input))
	for _, group := range input {
		aggregationType := entities.AggregationType(group.AggregationType)
		item := entities.SignalAggregationGroup{
			Name:            group.Name,
			DisplayName:     pointer.ToOrNil(group.DisplayName),
			AggregationType: pointer.To(aggregationType),
			Unit:            pointer.ToOrNil(entities.AggregationUnit(group.Unit)),
			IgnoreUnknown:   pointer.To(group.IgnoreUnknownEnabled),
			Members:         group.Members,
		}

		if dependencyUsesThresholds(aggregationType) {
			item.UnhealthyThreshold = group.UnhealthyThreshold
			if len(group.DegradedThreshold) > 0 {
				item.DegradedThreshold = pointer.To(group.DegradedThreshold[0].Value)
			}
		}

		result = append(result, item)
	}

	return &result, nil
}

func expandPlannedSignalAggregationGroups(data *pluginsdk.ResourceData, rawConfig cty.Value, input []SignalAggregationGroupModel) (*[]entities.SignalAggregationGroup, error) {
	if signalAggregationAttribute(rawConfig, signalAggregationGroupKey).IsNull() {
		return nil, nil
	}
	if !cloudHealthChanges(data)(signalAggregationGroupKey) {
		return nil, nil
	}
	return expandSignalAggregationGroups(rawConfig, input)
}

func signalAggregationGroupsForWrite(input *[]entities.SignalAggregationGroup) *[]entities.SignalAggregationGroup {
	groups := pointer.From(input)
	if len(groups) == 0 {
		// The API allows the property to be omitted but rejects an empty array.
		return nil
	}
	groups = slices.Clone(groups)
	for i := range groups {
		groups[i].AggregatedHealthState = nil
		groups[i].UnresolvedMembers = nil
	}
	return &groups
}

func flattenSignalAggregationGroups(input *[]entities.SignalAggregationGroup) []SignalAggregationGroupModel {
	result := make([]SignalAggregationGroupModel, 0, len(pointer.From(input)))
	for _, group := range pointer.From(input) {
		strategy := entities.AggregationTypeWorstOf
		if group.AggregationType != nil {
			strategy = *group.AggregationType
		}
		var degradedThreshold []SignalAggregationDegradedThresholdModel
		if group.DegradedThreshold != nil {
			degradedThreshold = []SignalAggregationDegradedThresholdModel{{Value: *group.DegradedThreshold}}
		}
		result = append(result, SignalAggregationGroupModel{
			Name:                  group.Name,
			DisplayName:           pointer.From(group.DisplayName),
			Members:               group.Members,
			AggregationType:       string(strategy),
			Unit:                  pointer.FromEnum(group.Unit),
			UnhealthyThreshold:    group.UnhealthyThreshold,
			DegradedThreshold:     degradedThreshold,
			IgnoreUnknownEnabled:  group.IgnoreUnknown == nil || *group.IgnoreUnknown,
			AggregatedHealthState: pointer.FromEnum(group.AggregatedHealthState),
			UnresolvedMembers:     pointer.From(group.UnresolvedMembers),
		})
	}
	return result
}

func signalAggregationAttribute(value cty.Value, key string) cty.Value {
	if value.IsNull() || !value.IsKnown() || !value.Type().IsObjectType() || !value.Type().HasAttribute(key) {
		return cty.NullVal(cty.DynamicPseudoType)
	}
	return value.GetAttr(key)
}

// withoutEmptyDegradedThreshold treats an empty `degraded_threshold` list as not set, because the shared
// threshold checks count any non-null value as set.
func withoutEmptyDegradedThreshold(group cty.Value) cty.Value {
	threshold := signalAggregationAttribute(group, "degraded_threshold")
	if threshold.IsNull() || !threshold.IsKnown() || !threshold.CanIterateElements() || threshold.LengthInt() > 0 {
		return group
	}

	attributes := group.AsValueMap()
	attributes["degraded_threshold"] = cty.NullVal(threshold.Type())

	return cty.ObjectVal(attributes)
}
