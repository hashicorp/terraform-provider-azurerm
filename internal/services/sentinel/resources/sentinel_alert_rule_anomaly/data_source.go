// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinel_alert_rule_anomaly

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/operationalinsights/2023-09-01/workspaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/securityinsights/2022-10-01-preview/securitymlanalyticssettings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sentinelclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sentinel/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/sentinel/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type AlertRuleAnomalyDataSourceModel struct {
	Name                         string                                          `tfschema:"name"`
	DisplayName                  string                                          `tfschema:"display_name"`
	WorkspaceId                  string                                          `tfschema:"log_analytics_workspace_id"`
	AnomalyVersion               string                                          `tfschema:"anomaly_version"`
	AnomalySettingsVersion       int64                                           `tfschema:"anomaly_settings_version"`
	Description                  string                                          `tfschema:"description"`
	Enabled                      bool                                            `tfschema:"enabled"`
	Frequency                    string                                          `tfschema:"frequency"`
	RequiredDataConnectors       []helpers.AnomalyRuleRequiredDataConnectorModel `tfschema:"required_data_connector"`
	SettingsDefinitionId         string                                          `tfschema:"settings_definition_id"`
	Mode                         string                                          `tfschema:"mode"`
	Tactics                      []string                                        `tfschema:"tactics"`
	Techniques                   []string                                        `tfschema:"techniques"`
	ThresholdObservation         []helpers.AnomalyRuleThresholdModel             `tfschema:"threshold_observation"`
	MultiSelectObservation       []helpers.AnomalyRuleMultiSelectModel           `tfschema:"multi_select_observation"`
	SingleSelectObservation      []helpers.AnomalyRuleSingleSelectModel          `tfschema:"single_select_observation"`
	PrioritizeExcludeObservation []helpers.AnomalyRulePriorityModel              `tfschema:"prioritized_exclude_observation"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (a DataSource) Arguments() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Description:  "The GUID of this Sentinel Alert Rule Template.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringIsNotEmpty,
			ExactlyOneOf: []string{"name", "display_name"},
		},

		"display_name": {
			Description:  "The display name of this Sentinel Alert Rule Template.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringIsNotEmpty,
			ExactlyOneOf: []string{"name", "display_name"},
		},

		"log_analytics_workspace_id": {
			Description:  "The ID of the Log Analytics Workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: workspaces.ValidateWorkspaceID,
		},
	}
}

func (a DataSource) Attributes() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"anomaly_version": {
			Description: "The anomaly version of the Anomaly Alert Rule.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"anomaly_settings_version": {
			Description: "The version of the Anomaly Security ML Analytics Settings.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"description": {
			Description: "The description of the Anomaly Alert Rule.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"enabled": {
			Description: "Whether the Anomaly Alert Rule is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"frequency": {
			Description: "The frequency the Anomaly Alert Rule will be run.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"required_data_connector": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"connector_id": {
						Description: "The ID of the required Data Connector.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"data_types": {
						Description: "A list of data types of the required Data Connector.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &schema.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},

		"mode": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"settings_definition_id": {
			Description: "The ID of the anomaly settings definition ID.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tactics": {
			Description: "A list of categories of attacks by which to classify the rule.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &schema.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"techniques": {
			Description: "A list of techniques of attacks by which to classify the rule.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &schema.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"multi_select_observation": helpers.AnomalyRuleMultiSelectSchema(),

		"single_select_observation": helpers.AnomalyRuleSingleSelectSchema(),

		"prioritized_exclude_observation": helpers.AnomalyRulePrioritySchema(),

		"threshold_observation": helpers.AnomalyRuleThresholdSchema(),
	}
}

func (a DataSource) ModelObject() any {
	return &AlertRuleAnomalyDataSourceModel{}
}

func (a DataSource) ResourceType() string {
	return "azurerm_sentinel_alert_rule_anomaly"
}

func (a DataSource) Description() string {
	return "Use this data source to access information about an existing Anomaly Alert Rule."
}

func (a DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var config AlertRuleAnomalyDataSourceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			client := sentinelclient.From(metadata.Client).AnalyticsSettingsClient

			workspaceId, err := workspaces.ParseWorkspaceID(config.WorkspaceId)
			if err != nil {
				return err
			}

			items, err := client.ListComplete(ctx, securitymlanalyticssettings.WorkspaceId(*workspaceId))
			if err != nil {
				return fmt.Errorf("listing alerts rules on %s: %+v", workspaceId, err)
			}

			var rule *securitymlanalyticssettings.AnomalySecurityMLAnalyticsSettings
			var ruleName string
			for _, item := range items.Items {
				v, ok := item.(securitymlanalyticssettings.AnomalySecurityMLAnalyticsSettings)
				if !ok {
					continue
				}

				switch {
				case config.Name != "":
					if strings.EqualFold(pointer.From(v.Name), config.Name) {
						ruleName = config.Name
						rule = &v
						break
					}
				case config.DisplayName != "":
					if v.Properties != nil && strings.EqualFold(v.Properties.DisplayName, config.DisplayName) {
						ruleName = config.DisplayName
						rule = &v
						break
					}
				}
			}

			if rule == nil {
				return fmt.Errorf("retrieving anomaly rule (%s): not found", ruleName)
			}

			metadata.SetID(securitymlanalyticssettings.NewSecurityMLAnalyticsSettingID(workspaceId.SubscriptionId, workspaceId.ResourceGroupName, workspaceId.WorkspaceName, pointer.From(rule.Name)))

			state := AlertRuleAnomalyDataSourceModel{
				WorkspaceId: workspaceId.ID(),
			}

			state.Name = pointer.From(rule.Name)
			if props := rule.Properties; props != nil {
				state.Mode = string(props.SettingsStatus)
				state.DisplayName = props.DisplayName
				state.AnomalyVersion = props.AnomalyVersion
				state.AnomalySettingsVersion = pointer.From(props.AnomalySettingsVersion)
				state.Description = pointer.From(props.Description)
				state.Enabled = props.Enabled
				state.Frequency = props.Frequency
				state.RequiredDataConnectors = helpers.FlattenSentinelAlertRuleAnomalyRequiredDataConnectors(props.RequiredDataConnectors)
				state.SettingsDefinitionId = pointer.From(props.SettingsDefinitionId)
				state.Tactics = pointer.FromEnumSlice(props.Tactics)
				state.Techniques = pointer.From(props.Techniques)

				if co := props.CustomizableObservations; co != nil {
					state.MultiSelectObservation = helpers.FlattenSentinelAlertRuleAnomalyMultiSelect(co.MultiSelectObservations)
					state.SingleSelectObservation = helpers.FlattenSentinelAlertRuleAnomalySingleSelect(co.SingleSelectObservations)
					state.PrioritizeExcludeObservation = helpers.FlattenSentinelAlertRuleAnomalyPriority(co.PrioritizeExcludeObservations)
					state.ThresholdObservation = helpers.FlattenSentinelAlertRuleAnomalyThreshold(co.ThresholdObservations)
				}
			}

			return metadata.Encode(&state)
		},
	}
}
