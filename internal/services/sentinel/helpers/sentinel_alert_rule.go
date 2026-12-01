// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/securityinsights/2023-12-01-preview/alertrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sentinelclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sentinel/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func ImportSentinelAlertRule(expectKind alertrules.AlertRuleKind) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
		id, err := alertrules.ParseAlertRuleID(d.Id())
		if err != nil {
			return nil, err
		}

		client := sentinelclient.From(meta).AlertRulesClient
		resp, err := client.Get(ctx, *id)
		if err != nil {
			return nil, fmt.Errorf("retrieving Sentinel Alert Rule %q: %+v", id, err)
		}

		if err = AssertAlertRuleKind(resp.Model, expectKind); err != nil {
			return nil, err
		}
		return []*pluginsdk.ResourceData{d}, nil
	}
}

func ImportSentinelAlertRuleForTypedSdk(expectKind alertrules.AlertRuleKind) sdk.ResourceRunFunc {
	return func(ctx context.Context, metadata sdk.ResourceMetaData) error {
		id, err := alertrules.ParseAlertRuleID(metadata.ResourceData.Id())
		if err != nil {
			return err
		}

		client := sentinelclient.From(metadata.Client).AlertRulesClient
		resp, err := client.Get(ctx, *id)
		if err != nil {
			return fmt.Errorf("retrieving Sentinel Alert Rule %q: %+v", id, err)
		}

		if err := AssertAlertRuleKind(resp.Model, expectKind); err != nil {
			return err
		}
		return nil
	}
}

func AssertAlertRuleKind(rule alertrules.AlertRule, expectKind alertrules.AlertRuleKind) error {
	if rule == nil {
		return errors.New("model was nil")
	}

	var kind alertrules.AlertRuleKind
	switch rule.(type) {
	case alertrules.MLBehaviorAnalyticsAlertRule:
		kind = alertrules.AlertRuleKindMLBehaviorAnalytics
	case alertrules.FusionAlertRule:
		kind = alertrules.AlertRuleKindFusion
	case alertrules.MicrosoftSecurityIncidentCreationAlertRule:
		kind = alertrules.AlertRuleKindMicrosoftSecurityIncidentCreation
	case alertrules.ScheduledAlertRule:
		kind = alertrules.AlertRuleKindScheduled
	case alertrules.NrtAlertRule:
		kind = alertrules.AlertRuleKindNRT
	case alertrules.ThreatIntelligenceAlertRule:
		kind = alertrules.AlertRuleKindThreatIntelligence
	}
	if expectKind != kind {
		return fmt.Errorf("'Sentinel Alert Rule' has mismatched kind, expected: `%s`, got `%s`", expectKind, kind)
	}
	return nil
}

func ExpandAlertRuleTactics(input []any) *[]alertrules.AttackTactic {
	result := make([]alertrules.AttackTactic, 0)

	for _, e := range input {
		result = append(result, alertrules.AttackTactic(e.(string)))
	}

	return &result
}

func FlattenAlertRuleTactics(input *[]alertrules.AttackTactic) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0)

	for _, e := range *input {
		output = append(output, string(e))
	}

	return output
}

func ExpandAlertRuleTechnicals(input []any) *[]string {
	result := make([]string, 0)

	for _, e := range input {
		result = append(result, e.(string))
	}

	return &result
}

func ExpandAlertRuleIncidentConfiguration(input []any, createIncidentKey string, withGroupByPrefix bool) *alertrules.IncidentConfiguration {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	raw := input[0].(map[string]any)

	return &alertrules.IncidentConfiguration{
		CreateIncident:        raw[createIncidentKey].(bool),
		GroupingConfiguration: ExpandAlertRuleGrouping(raw["grouping"].([]any), withGroupByPrefix),
	}
}

func FlattenAlertRuleIncidentConfiguration(input *alertrules.IncidentConfiguration, createIncidentKey string, withGroupByPrefix bool) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			createIncidentKey: input.CreateIncident,
			"grouping":        FlattenAlertRuleGrouping(input.GroupingConfiguration, withGroupByPrefix),
		},
	}
}

func ExpandAlertRuleEventGroupingSetting(input []any) *alertrules.EventGroupingSettings {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)
	result := alertrules.EventGroupingSettings{}

	if aggregationKind := v["aggregation_method"].(string); aggregationKind != "" {
		result.AggregationKind = pointer.ToEnum[alertrules.EventGroupingAggregationKind](aggregationKind)
	}

	return &result
}

func ExpandAlertRuleGrouping(input []any, withGroupPrefix bool) *alertrules.GroupingConfiguration {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	raw := input[0].(map[string]any)

	output := &alertrules.GroupingConfiguration{
		Enabled:              raw["enabled"].(bool),
		ReopenClosedIncident: raw["reopen_closed_incidents"].(bool),
		LookbackDuration:     raw["lookback_duration"].(string),
		MatchingMethod:       alertrules.MatchingMethod(raw["entity_matching_method"].(string)),
	}

	key := "by_entities"
	if withGroupPrefix {
		key = "group_" + key
	}
	groupByEntitiesList := raw[key].([]any)
	groupByEntities := make([]alertrules.EntityMappingType, len(groupByEntitiesList))
	for idx, t := range groupByEntitiesList {
		groupByEntities[idx] = alertrules.EntityMappingType(t.(string))
	}
	output.GroupByEntities = &groupByEntities

	key = "by_alert_details"
	if withGroupPrefix {
		key = "group_" + key
	}
	groupByAlertDetailsList := raw[key].([]any)
	groupByAlertDetails := make([]alertrules.AlertDetail, len(groupByAlertDetailsList))
	for idx, t := range groupByAlertDetailsList {
		groupByAlertDetails[idx] = alertrules.AlertDetail(t.(string))
	}
	output.GroupByAlertDetails = &groupByAlertDetails

	key = "by_custom_details"
	if withGroupPrefix {
		key = "group_" + key
	}
	output.GroupByCustomDetails = pluginsdk.ExpandStringSlice(raw[key].([]any))

	return output
}

func FlattenAlertRuleGrouping(input *alertrules.GroupingConfiguration, withGroupPrefix bool) []any {
	if input == nil {
		return []any{}
	}

	var groupByEntities []any
	if input.GroupByEntities != nil {
		for _, entity := range *input.GroupByEntities {
			groupByEntities = append(groupByEntities, string(entity))
		}
	}

	var groupByAlertDetails []any
	if input.GroupByAlertDetails != nil {
		for _, detail := range *input.GroupByAlertDetails {
			groupByAlertDetails = append(groupByAlertDetails, string(detail))
		}
	}

	var groupByCustomDetails []any
	if input.GroupByCustomDetails != nil {
		for _, detail := range *input.GroupByCustomDetails {
			groupByCustomDetails = append(groupByCustomDetails, detail)
		}
	}

	var (
		k1 = "by_entities"
		k2 = "by_alert_details"
		k3 = "by_custom_details"
	)

	if withGroupPrefix {
		k1 = "group_" + k1
		k2 = "group_" + k2
		k3 = "group_" + k3
	}
	return []any{
		map[string]any{
			"enabled":                 input.Enabled,
			"lookback_duration":       input.LookbackDuration,
			"reopen_closed_incidents": input.ReopenClosedIncident,
			"entity_matching_method":  string(input.MatchingMethod),
			k1:                        groupByEntities,
			k2:                        groupByAlertDetails,
			k3:                        groupByCustomDetails,
		},
	}
}

func FlattenAlertRuleEventGroupingSetting(input *alertrules.EventGroupingSettings) []any {
	if input == nil {
		return []any{}
	}

	var aggregationKind string
	if input.AggregationKind != nil {
		aggregationKind = string(*input.AggregationKind)
	}

	return []any{
		map[string]any{
			"aggregation_method": aggregationKind,
		},
	}
}

func ExpandAlertRuleAlertDetailsOverride(input []any) *alertrules.AlertDetailsOverride {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	b := input[0].(map[string]any)
	output := &alertrules.AlertDetailsOverride{}

	if v := b["description_format"]; v != "" {
		output.AlertDescriptionFormat = pointer.To(v.(string))
	}
	if v := b["display_name_format"]; v != "" {
		output.AlertDisplayNameFormat = pointer.To(v.(string))
	}
	if v := b["severity_column_name"]; v != "" {
		output.AlertSeverityColumnName = pointer.To(v.(string))
	}
	if v := b["tactics_column_name"]; v != "" {
		output.AlertTacticsColumnName = pointer.To(v.(string))
	}
	if v := b["dynamic_property"]; v != nil && len(v.([]any)) > 0 {
		output.AlertDynamicProperties = ExpandAlertRuleAlertDynamicProperties(v.([]any))
	}

	return output
}

func FlattenAlertRuleAlertDetailsOverride(input *alertrules.AlertDetailsOverride) []any {
	if input == nil {
		return []any{}
	}

	var dynamicProperties []any
	if input.AlertDynamicProperties != nil {
		dynamicProperties = FlattenAlertRuleAlertDynamicProperties(input.AlertDynamicProperties)
	}

	return []any{
		map[string]any{
			"description_format":   pointer.From(input.AlertDescriptionFormat),
			"display_name_format":  pointer.From(input.AlertDisplayNameFormat),
			"severity_column_name": pointer.From(input.AlertSeverityColumnName),
			"tactics_column_name":  pointer.From(input.AlertTacticsColumnName),
			"dynamic_property":     dynamicProperties,
		},
	}
}

func ExpandAlertRuleAlertDynamicProperties(input []any) *[]alertrules.AlertPropertyMapping {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	output := make([]alertrules.AlertPropertyMapping, 0, len(input))
	for _, v := range input {
		b := v.(map[string]any)
		output = append(output, alertrules.AlertPropertyMapping{
			AlertProperty: pointer.ToEnum[alertrules.AlertProperty](b["name"].(string)),
			Value:         pointer.To(b["value"].(string)),
		})
	}

	return &output
}

func FlattenAlertRuleAlertDynamicProperties(input *[]alertrules.AlertPropertyMapping) []any {
	if input == nil || len(*input) == 0 {
		return []any{}
	}

	output := make([]any, 0, len(*input))
	for _, i := range *input {
		name := ""
		if i.AlertProperty != nil {
			name = string(*i.AlertProperty)
		}
		output = append(output, map[string]any{
			"name":  name,
			"value": i.Value,
		})
	}

	return output
}

func ExpandAlertRuleEntityMapping(input []any) *[]alertrules.EntityMapping {
	if len(input) == 0 {
		return nil
	}

	result := make([]alertrules.EntityMapping, 0, len(input))
	for _, e := range input {
		b := e.(map[string]any)
		result = append(result, alertrules.EntityMapping{
			EntityType:    pointer.ToEnum[alertrules.EntityMappingType](b["entity_type"].(string)),
			FieldMappings: ExpandAlertRuleFieldMapping(b["field_mapping"].([]any)),
		})
	}

	return &result
}

func FlattenAlertRuleEntityMapping(input *[]alertrules.EntityMapping) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0, len(*input))
	for _, e := range *input {
		entityType := ""
		if e.EntityType != nil {
			entityType = string(*e.EntityType)
		}
		output = append(output, map[string]any{
			"entity_type":   entityType,
			"field_mapping": FlattenAlertRuleFieldMapping(e.FieldMappings),
		})
	}

	return output
}

func ExpandAlertRuleFieldMapping(input []any) *[]alertrules.FieldMapping {
	if len(input) == 0 {
		return nil
	}

	result := make([]alertrules.FieldMapping, 0, len(input))
	for _, e := range input {
		b := e.(map[string]any)
		result = append(result, alertrules.FieldMapping{
			Identifier: pointer.To(b["identifier"].(string)),
			ColumnName: pointer.To(b["column_name"].(string)),
		})
	}

	return &result
}

func FlattenAlertRuleFieldMapping(input *[]alertrules.FieldMapping) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0, len(*input))
	for _, e := range *input {
		output = append(output, map[string]any{
			"identifier":  pointer.From(e.Identifier),
			"column_name": pointer.From(e.ColumnName),
		})
	}

	return output
}

func ExpandAlertRuleSentinelEntityMapping(input []any) *[]alertrules.SentinelEntityMapping {
	if len(input) == 0 {
		return nil
	}

	result := make([]alertrules.SentinelEntityMapping, 0, len(input))
	for _, e := range input {
		b := e.(map[string]any)
		result = append(result, alertrules.SentinelEntityMapping{
			ColumnName: pointer.To(b["column_name"].(string)),
		})
	}

	return &result
}

func FlattenAlertRuleSentinelEntityMapping(input *[]alertrules.SentinelEntityMapping) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0, len(*input))
	for _, e := range *input {
		output = append(output, map[string]any{
			"column_name": pointer.From(e.ColumnName),
		})
	}

	return output
}
