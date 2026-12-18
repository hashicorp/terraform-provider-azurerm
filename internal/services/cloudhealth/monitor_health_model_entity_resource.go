// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-azure-sdk/resource-manager/insights/2023-01-01/actiongroupsapis"
	"github.com/hashicorp/go-azure-sdk/resource-manager/monitor/2023-04-03/azuremonitorworkspaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/operationalinsights/2020-08-01/workspaces"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cloudhealthclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cloudhealth/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cloudhealth/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

const (
	healthModelEntityMaxSignals            = 50
	healthObjectivePercentageKey           = "health_objective_percentage"
	healthObjectivePercentageConfiguredKey = "health_objective_percentage_configured"
)

type HealthModelEntityResource struct{}

var _ sdk.ResourceWithUpdate = HealthModelEntityResource{}

var _ sdk.ResourceWithCustomizeDiff = HealthModelEntityResource{}

var _ sdk.ResourceWithConfigValidation = HealthModelEntityResource{}

type HealthModelEntityResourceModel struct {
	Name                                  string                `tfschema:"name"`
	HealthModelId                         string                `tfschema:"health_model_id"`
	DisplayName                           string                `tfschema:"display_name"`
	HealthObjectivePercentage             *float64              `tfschema:"health_objective_percentage"`
	HealthObjectivePercentageConfigured   bool                  `tfschema:"health_objective_percentage_configured"`
	Impact                                string                `tfschema:"impact"`
	CanvasPosition                        []CanvasPositionModel `tfschema:"canvas_position"`
	Icon                                  []IconModel           `tfschema:"icon"`
	SignalGroup                           []SignalGroupModel    `tfschema:"signal_group"`
	Alert                                 []EntityAlertModel    `tfschema:"alert"`
	Tags                                  map[string]string     `tfschema:"tags"`
	HealthState                           string                `tfschema:"health_state"`
	DiscoveredBy                          string                `tfschema:"discovered_by"`
	DependencyDegradedThresholdConfigured bool                  `tfschema:"dependency_degraded_threshold_configured"`

	SignalAggregationGroup []SignalAggregationGroupModel `tfschema:"signal_aggregation_group"`
}

type CanvasPositionModel struct {
	X float64 `tfschema:"x"`
	Y float64 `tfschema:"y"`
}

type IconModel struct {
	Name             string `tfschema:"name"`
	CustomDataBase64 string `tfschema:"custom_data_base64"`
}

type SignalGroupModel struct {
	AzureResource         []AzureResourceSignalGroupModel         `tfschema:"azure_resource"`
	AzureLogAnalytics     []LogAnalyticsSignalGroupModel          `tfschema:"azure_log_analytics"`
	AzureMonitorWorkspace []AzureMonitorWorkspaceSignalGroupModel `tfschema:"azure_monitor_workspace"`
	Dependency            []DependencySignalGroupModel            `tfschema:"dependency"`
}

type AzureResourceSignalGroupModel struct {
	AuthenticationSettingName string                     `tfschema:"authentication_setting_name"`
	TargetResourceId          string                     `tfschema:"target_resource_id"`
	ResourceHealthEnabled     bool                       `tfschema:"resource_health_enabled"`
	Signal                    []AzureResourceSignalModel `tfschema:"signal"`
}

type AzureResourceSignalModel struct {
	Name                 string                `tfschema:"name"`
	MetricNamespace      string                `tfschema:"metric_namespace"`
	MetricName           string                `tfschema:"metric_name"`
	AggregationType      string                `tfschema:"aggregation_type"`
	TimeGrain            string                `tfschema:"time_grain"`
	EvaluationRule       []EvaluationRuleModel `tfschema:"evaluation_rule"`
	DisplayName          string                `tfschema:"display_name"`
	DimensionFilter      string                `tfschema:"dimension_filter"`
	RefreshInterval      string                `tfschema:"refresh_interval"`
	DataUnit             string                `tfschema:"data_unit"`
	SignalDefinitionName string                `tfschema:"signal_definition_name"`
}

type LogAnalyticsSignalGroupModel struct {
	AuthenticationSettingName string                    `tfschema:"authentication_setting_name"`
	LogAnalyticsWorkspaceId   string                    `tfschema:"log_analytics_workspace_id"`
	Signal                    []LogAnalyticsSignalModel `tfschema:"signal"`
}

type LogAnalyticsSignalModel struct {
	Name                 string                `tfschema:"name"`
	QueryText            string                `tfschema:"query_text"`
	EvaluationRule       []EvaluationRuleModel `tfschema:"evaluation_rule"`
	TimeGrain            string                `tfschema:"time_grain"`
	ValueColumnName      string                `tfschema:"value_column_name"`
	DisplayName          string                `tfschema:"display_name"`
	RefreshInterval      string                `tfschema:"refresh_interval"`
	DataUnit             string                `tfschema:"data_unit"`
	SignalDefinitionName string                `tfschema:"signal_definition_name"`
}

type AzureMonitorWorkspaceSignalGroupModel struct {
	AuthenticationSettingName string                         `tfschema:"authentication_setting_name"`
	MonitorWorkspaceId        string                         `tfschema:"monitor_workspace_id"`
	Signal                    []PrometheusMetricsSignalModel `tfschema:"signal"`
}

type PrometheusMetricsSignalModel struct {
	Name                 string                `tfschema:"name"`
	QueryText            string                `tfschema:"query_text"`
	EvaluationRule       []EvaluationRuleModel `tfschema:"evaluation_rule"`
	TimeGrain            string                `tfschema:"time_grain"`
	DisplayName          string                `tfschema:"display_name"`
	RefreshInterval      string                `tfschema:"refresh_interval"`
	DataUnit             string                `tfschema:"data_unit"`
	SignalDefinitionName string                `tfschema:"signal_definition_name"`
}

type DependencySignalGroupModel struct {
	AggregationType      string  `tfschema:"aggregation_type"`
	Unit                 string  `tfschema:"unit"`
	UnhealthyThreshold   float64 `tfschema:"unhealthy_threshold"`
	DegradedThreshold    float64 `tfschema:"degraded_threshold"`
	IgnoreUnknownEnabled bool    `tfschema:"ignore_unknown_enabled"`
}

type EntityAlertModel struct {
	Unhealthy []AlertConfigurationModel `tfschema:"unhealthy"`
	Degraded  []AlertConfigurationModel `tfschema:"degraded"`
}

type AlertConfigurationModel struct {
	Severity       string   `tfschema:"severity"`
	Description    string   `tfschema:"description"`
	ActionGroupIds []string `tfschema:"action_group_ids"`
}

func (HealthModelEntityResource) ResourceType() string {
	return "azurerm_monitor_health_model_entity"
}

func (HealthModelEntityResource) ModelObject() interface{} {
	return &HealthModelEntityResourceModel{}
}

func (HealthModelEntityResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return entities.ValidateEntityID
}

func (HealthModelEntityResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:             pluginsdk.TypeString,
			Required:         true,
			ForceNew:         true,
			ValidateFunc:     validate.HealthModelChildName,
			DiffSuppressFunc: suppressRootEntityNameCaseDiff,
		},

		"health_model_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: entities.ValidateHealthmodelID,
		},

		"display_name": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(1, 260),
		},

		healthObjectivePercentageKey: {
			Type:         pluginsdk.TypeFloat,
			Optional:     true,
			ValidateFunc: validation.FloatBetween(0, 100),
		},

		"impact": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(entities.EntityImpactStandard),
			ValidateFunc: validation.StringInSlice(entities.PossibleValuesForEntityImpact(), false),
		},

		"canvas_position": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"x": {
						Type:     pluginsdk.TypeFloat,
						Required: true,
					},

					"y": {
						Type:     pluginsdk.TypeFloat,
						Required: true,
					},
				},
			},
		},

		"icon": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringLenBetween(1, 100),
					},

					"custom_data_base64": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.All(validation.StringLenBetween(1, 5000), validation.StringIsBase64),
					},
				},
			},
		},

		signalAggregationGroupKey: signalAggregationGroupSchema(),

		"signal_group": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"azure_resource": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"authentication_setting_name": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.HealthModelChildName,
								},

								"target_resource_id": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: azure.ValidateResourceID,
								},

								"resource_health_enabled": {
									Type:     pluginsdk.TypeBool,
									Optional: true,
									Default:  true,
								},

								"signal": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: healthModelEntityMaxSignals,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"name": {
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.HealthModelChildName,
											},

											"metric_namespace": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 256),
											},

											"metric_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 256),
											},

											"aggregation_type": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(entities.PossibleValuesForMetricAggregationType(), false),
											},

											"time_grain": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.All(validation.StringLenBetween(1, 100), validation.ISO8601Duration),
											},

											"evaluation_rule": instanceEvaluationRuleSchema(),

											"display_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 260),
											},

											"dimension_filter": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 2048),
											},

											"refresh_interval": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(entities.PossibleValuesForRefreshInterval(), false),
											},

											"data_unit": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 100),
											},

											"signal_definition_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validate.HealthModelChildName,
											},
										},
									},
								},
							},
						},
					},

					"azure_log_analytics": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"authentication_setting_name": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.HealthModelChildName,
								},

								"log_analytics_workspace_id": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: workspaces.ValidateWorkspaceID,
								},

								"signal": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: healthModelEntityMaxSignals,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"name": {
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.HealthModelChildName,
											},

											"query_text": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 5000),
											},

											"evaluation_rule": instanceEvaluationRuleSchema(),

											"time_grain": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.All(validation.StringLenBetween(1, 100), validation.ISO8601Duration),
											},

											"value_column_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 100),
											},

											"display_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 260),
											},

											"refresh_interval": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(entities.PossibleValuesForRefreshInterval(), false),
											},

											"data_unit": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 100),
											},

											"signal_definition_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validate.HealthModelChildName,
											},
										},
									},
								},
							},
						},
					},

					"azure_monitor_workspace": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"authentication_setting_name": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.HealthModelChildName,
								},

								"monitor_workspace_id": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: azuremonitorworkspaces.ValidateAccountID,
								},

								"signal": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: healthModelEntityMaxSignals,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"name": {
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validate.HealthModelChildName,
											},

											"query_text": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 5000),
											},

											"evaluation_rule": instanceEvaluationRuleSchema(),

											"time_grain": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.All(validation.StringLenBetween(1, 100), validation.ISO8601Duration),
											},

											"display_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 260),
											},

											"refresh_interval": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(entities.PossibleValuesForRefreshInterval(), false),
											},

											"data_unit": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringLenBetween(1, 100),
											},

											"signal_definition_name": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validate.HealthModelChildName,
											},
										},
									},
								},
							},
						},
					},

					"dependency": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"aggregation_type": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(entities.PossibleValuesForAggregationType(), false),
								},

								"unit": {
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringInSlice(entities.PossibleValuesForAggregationUnit(), false),
								},

								"unhealthy_threshold": {
									Type:     pluginsdk.TypeFloat,
									Optional: true,
								},

								"degraded_threshold": {
									Type:     pluginsdk.TypeFloat,
									Optional: true,
								},

								"ignore_unknown_enabled": {
									Type:     pluginsdk.TypeBool,
									Optional: true,
									Default:  true,
								},
							},
						},
					},
				},
			},
		},

		"alert": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"unhealthy": alertConfigurationSchema(),
					"degraded":  alertConfigurationSchema(),
				},
			},
		},

		"tags": commonschema.Tags(),
	}
}

func alertConfigurationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"severity": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(entities.PossibleValuesForAlertSeverity(), false),
				},

				"description": {
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(1, 1000),
				},

				"action_group_ids": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MinItems: 1,
					MaxItems: 5,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.AsGeneratedID(actiongroupsapis.ParseActionGroupIDInsensitively),
					},
				},
			},
		},
	}
}

func (HealthModelEntityResource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"health_state": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"discovered_by": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		dependencyDegradedThresholdConfiguredKey: {
			Type:     pluginsdk.TypeBool,
			Computed: true,
		},

		healthObjectivePercentageConfiguredKey: {
			Type:     pluginsdk.TypeBool,
			Computed: true,
		},
	}
}

func (r HealthModelEntityResource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			rawConfig := metadata.ResourceDiff.GetRawConfig()

			if err := validateEntityRawConfig(rawConfig); err != nil {
				return err
			}

			if err := validateEvaluationRuleRawConfig(rawConfig); err != nil {
				return err
			}

			if err := validateDependencyRawConfig(rawConfig); err != nil {
				return err
			}

			if err := validateChangedSignalAggregationGroups(metadata.ResourceDiff); err != nil {
				return err
			}
			if err := planEntityNumericPresence(metadata.ResourceDiff, dependencyDegradedThresholdPath, dependencyDegradedThresholdConfiguredKey); err != nil {
				return err
			}
			return planEntityNumericPresence(metadata.ResourceDiff, healthObjectivePercentageKey, healthObjectivePercentageConfiguredKey)
		},
	}
}

// ValidateRawResourceConfig catches invalid static config during `terraform validate` while
// deferring unknown values that may resolve to null at plan time. CustomizeDiff repeats the checks
// after `ignore_changes` is applied.
func (HealthModelEntityResource) ValidateRawResourceConfig() []schema.ValidateRawResourceConfigFunc {
	return []schema.ValidateRawResourceConfigFunc{
		func(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
			for _, check := range []func(cty.Value) error{
				validateEntityRawConfig,
				func(rawConfig cty.Value) error { return validateEvaluationRules(rawConfig, true) },
				validateDependencyUnhealthyThresholdRawConfig,
			} {
				if err := check(req.RawConfig); err != nil {
					resp.Diagnostics = append(resp.Diagnostics, diag.FromErr(err)...)
				}
			}
		},
	}
}

func (r HealthModelEntityResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cloudhealthclient.From(metadata.Client).Entities

			var config HealthModelEntityResourceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			healthModelId, err := entities.ParseHealthmodelID(config.HealthModelId)
			if err != nil {
				return err
			}

			id := entities.NewEntityID(healthModelId.SubscriptionId, healthModelId.ResourceGroupName, healthModelId.HealthmodelName, config.Name)
			defer lockRootEntity(id)()

			var existingProperties *entities.EntityProperties
			skipImportCheck := features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources

			if !skipImportCheck {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					if !isRootEntity(id) || !isDefaultRootEntity(existing.Model, healthModelId.HealthmodelName) {
						return metadata.ResourceRequiresImport(r.ResourceType(), id)
					}
					if existing.Model != nil {
						existingProperties = existing.Model.Properties
					}
				}
			}

			rawConfig, err := metadata.GetRawConfig()
			if err != nil {
				return fmt.Errorf("reading raw configuration for %s: %+v", id, err)
			}

			config.HealthObjectivePercentage = plannedHealthObjective(metadata.ResourceData, rawConfig, config.HealthObjectivePercentage)
			degradedThresholdConfigured := plannedEntityNumericPresence(metadata.ResourceData, dependencyDegradedThresholdConfigured(rawConfig), dependencyDegradedThresholdConfiguredKey)
			props := expandHealthModelEntityProperties(config, degradedThresholdConfigured)
			setEntityRefreshDefaults(props.SignalGroups, entityRefreshConfiguration(metadata.ResourceData, rawConfig))
			groups, err := expandSignalAggregationGroups(rawConfig, config.SignalAggregationGroup)
			if err != nil {
				return fmt.Errorf("expanding signal aggregation groups for %s: %+v", id, err)
			}
			if groups == nil && skipImportCheck {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("retrieving existing signal aggregation groups for %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) && existing.Model != nil {
					existingProperties = existing.Model.Properties
				}
			}
			if groups == nil && existingProperties != nil {
				groups = existingProperties.SignalAggregationGroups
			}
			props.SignalAggregationGroups = signalAggregationGroupsForWrite(groups)
			payload := entities.Entity{
				Properties: props,
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, metadata.SetIDCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)

			return nil
		},
	}
}

func (HealthModelEntityResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cloudhealthclient.From(metadata.Client).Entities

			id, err := entities.ParseEntityID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			state := HealthModelEntityResourceModel{
				Name:          id.EntityName,
				HealthModelId: entities.NewHealthmodelID(id.SubscriptionId, id.ResourceGroupName, id.HealthmodelName).ID(),
			}

			if model := resp.Model; model != nil && model.Properties != nil {
				props := *model.Properties

				state.DisplayName = pointer.From(props.DisplayName)
				state.HealthObjectivePercentage = props.HealthObjective
				state.HealthObjectivePercentageConfigured = props.HealthObjective != nil
				state.Tags = pointer.From(props.Tags)
				state.DiscoveredBy = pointer.From(props.DiscoveredBy)

				if props.Impact != nil {
					state.Impact = string(*props.Impact)
				}

				if props.HealthState != nil {
					state.HealthState = string(*props.HealthState)
				}

				state.CanvasPosition = flattenHealthModelEntityCanvasPosition(props.CanvasPosition)
				state.Icon = flattenHealthModelEntityIcon(props.Icon)
				state.SignalGroup, err = flattenHealthModelEntitySignalGroups(props.SignalGroups)
				if err != nil {
					return fmt.Errorf("flattening signal groups for %s: %+v", *id, err)
				}
				if groups := props.SignalGroups; groups != nil && groups.Dependencies != nil {
					state.DependencyDegradedThresholdConfigured = groups.Dependencies.DegradedThreshold != nil
				}
				state.SignalAggregationGroup = flattenSignalAggregationGroups(props.SignalAggregationGroups)
				state.Alert, err = flattenHealthModelEntityAlerts(props.Alerts)
				if err != nil {
					return fmt.Errorf("flattening alerts for %s: %+v", *id, err)
				}
			}

			rawConfig, err := metadata.GetRawConfig()
			if err != nil {
				return fmt.Errorf("reading raw configuration for %s: %+v", *id, err)
			}
			normalizeEntitySignalState(&state, entityRefreshConfiguration(metadata.ResourceData, rawConfig))
			return metadata.Encode(&state)
		},
	}
}

func (HealthModelEntityResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cloudhealthclient.From(metadata.Client).Entities

			id, err := entities.ParseEntityID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			defer lockRootEntity(*id)()

			var config HealthModelEntityResourceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			rawConfig, err := metadata.GetRawConfig()
			if err != nil {
				return fmt.Errorf("reading raw configuration for %s: %+v", *id, err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if existing.Model == nil || existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: missing model or properties", *id)
			}
			config.HealthObjectivePercentage = plannedHealthObjective(metadata.ResourceData, rawConfig, config.HealthObjectivePercentage)
			degradedThresholdConfigured := plannedEntityNumericPresence(metadata.ResourceData, dependencyDegradedThresholdConfigured(rawConfig), dependencyDegradedThresholdConfiguredKey)
			props := expandHealthModelEntityProperties(config, degradedThresholdConfigured)
			props.SignalAggregationGroups, err = expandPlannedSignalAggregationGroups(metadata.ResourceData, rawConfig, config.SignalAggregationGroup)
			if err != nil {
				return fmt.Errorf("expanding signal aggregation groups for %s: %+v", *id, err)
			}
			hasChange := cloudHealthChanges(metadata.ResourceData)
			entityHasChange := func(path string) bool {
				return hasChange(path) ||
					path == dependencyDegradedThresholdPath && hasChange(dependencyDegradedThresholdConfiguredKey) ||
					path == healthObjectivePercentageKey && hasChange(healthObjectivePercentageConfiguredKey)
			}
			payload := entities.Entity{
				Properties: mergeHealthModelEntityProperties(*existing.Model.Properties, props, entityHasChange),
			}

			setEntityRefreshDefaults(payload.Properties.SignalGroups, entityRefreshConfiguration(metadata.ResourceData, rawConfig))
			if err := client.CreateOrUpdateThenPoll(ctx, *id, payload); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}

func (HealthModelEntityResource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			clients := cloudhealthclient.From(metadata.Client)
			client := clients.Entities

			id, err := entities.ParseEntityID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			// Azure creates and deletes the root Entity with its Health Model, so Delete resets its settings instead.
			if isRootEntity(*id) {
				return resetRootHealthModelEntity(ctx, client, clients.HealthModels, *id)
			}

			resp, err := client.Delete(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return nil
				}
				if resp.OData != nil && resp.OData.Error != nil && resp.OData.Error.Code != nil && *resp.OData.Error.Code == "CannotDeleteRootEntity" {
					return resetRootHealthModelEntity(ctx, client, clients.HealthModels, *id)
				}
				return fmt.Errorf("deleting %s: %+v", *id, err)
			}

			if err := resp.Poller.PollUntilDone(ctx); err != nil {
				return fmt.Errorf("polling after delete of %s: %+v", *id, err)
			}

			return nil
		},
	}
}
