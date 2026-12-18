// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package cloudhealth_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/healthmodels"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/relationships"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cloudhealthclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cloudhealth/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MonitorHealthModelEntityResource struct{}

func TestAccMonitorHealthModelEntity_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorHealthModelEntity_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccMonitorHealthModelEntity_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorHealthModelEntity_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

// TestAccMonitorHealthModelEntity_dependencyAggregation covers the grouping-entity shape, where health
// rolls up from child entities instead of from an Azure resource's own signals. It then moves between
// `WorstOf` and a counting aggregation, since the service takes a unit and thresholds only for the
// counting ones and the SDK diff cannot see a threshold of zero appear or disappear.
func TestAccMonitorHealthModelEntity_dependencyAggregation(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dependencyAggregation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.worstOfAggregation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.aggregation_type").HasValue("WorstOf"),
			),
		},
		data.ImportStep(),
		{
			Config: r.countingAggregationWithZeroThreshold(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.aggregation_type").HasValue("MaxNotHealthy"),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.unit").HasValue("Absolute"),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.unhealthy_threshold").HasValue("0"),
			),
		},
		data.ImportStep(),
		{
			Config: r.worstOfAggregation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.aggregation_type").HasValue("WorstOf"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorHealthModelEntity_zeroValues(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.zeroValues(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("health_objective_percentage").HasValue("0"),
				check.That(data.ResourceName).Key("health_objective_percentage_configured").HasValue("true"),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.degraded_threshold").HasValue("0"),
				check.That(data.ResourceName).Key("dependency_degraded_threshold_configured").HasValue("true"),
			),
		},
		data.ImportStep(),
		{
			Config: r.zeroValues(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("health_objective_percentage_configured").HasValue("false"),
				check.That(data.ResourceName).Key("dependency_degraded_threshold_configured").HasValue("false"),
			),
		},
		data.ImportStep(),
		{
			Config: r.zeroValues(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("health_objective_percentage").HasValue("0"),
				check.That(data.ResourceName).Key("health_objective_percentage_configured").HasValue("true"),
				check.That(data.ResourceName).Key("signal_group.0.dependency.0.degraded_threshold").HasValue("0"),
				check.That(data.ResourceName).Key("dependency_degraded_threshold_configured").HasValue("true"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMonitorHealthModelEntity_signalCoverage(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.signalCoverage(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

// TestAccMonitorHealthModelEntity_refreshInterval covers a signal that sets no `refresh_interval`.
// The service then reports its own default interval, which the provider keeps out of state, so
// omitting the argument must plan no change and removing an override must restore that default.
func TestAccMonitorHealthModelEntity_refreshInterval(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	intervalKey := "signal_group.0.azure_resource.0.signal.0.refresh_interval"
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.refreshInterval(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		// Import has no configuration to show the interval was omitted, so it reports the service default.
		data.ImportStep(intervalKey),
		{
			Config: r.refreshInterval(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key(intervalKey).HasValue("PT5M"),
			),
		},
		data.ImportStep(),
		{
			Config: r.refreshInterval(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(intervalKey),
	})
}

func TestAccMonitorHealthModelEntity_dynamicOperatorWithThreshold(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.dynamicOperatorWithThreshold(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`threshold` cannot be set in `evaluation_rule.unhealthy` when `operator` is `Dynamic`"),
		},
	})
}

func TestAccMonitorHealthModelEntity_worstOfWithThreshold(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.worstOfWithThreshold(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`unhealthy_threshold` cannot be set in `signal_group.dependency` when `aggregation_type` is `WorstOf`"),
		},
	})
}

func TestAccMonitorHealthModelEntity_countingAggregationWithoutThreshold(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.countingAggregationWithoutThreshold(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`unhealthy_threshold` must be set in `signal_group.dependency` when `aggregation_type` is `MinHealthy`"),
		},
	})
}

func TestAccMonitorHealthModelEntity_countingAggregationWithoutUnit(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.countingAggregationWithoutUnit(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`unit` must be set in `signal_group.dependency` when `aggregation_type` is `MaxNotHealthy`"),
		},
	})
}

func TestAccMonitorHealthModelEntity_root(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.rootComplete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.assertRootCustomized, "azurerm_monitor_health_model.test"),
			),
		},
		data.ImportStep("health_state", "signal_aggregation_group.0.aggregated_health_state", "signal_aggregation_group.0.unresolved_members"),
		{
			Config: r.rootRemoved(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionDestroy),
					plancheck.ExpectResourceAction("azurerm_monitor_health_model_relationship.test", plancheck.ResourceActionNoop),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.assertRootResetToDefaults, "azurerm_monitor_health_model.test"),
				data.CheckWithClientForResource(r.assertRelationshipExists, "azurerm_monitor_health_model_relationship.test"),
			),
		},
		{
			Config: r.rootMinimal(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("health_state"),
	})
}

func TestAccMonitorHealthModelEntity_rootRequiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.rootMinimal(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.rootRequiresImport),
	})
}

func TestAccMonitorHealthModelEntity_rootBrownfieldRequiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.template(data),
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.customizeRootExternally, "azurerm_monitor_health_model.test"),
			),
		},
		data.RequiresImportErrorStep(r.rootComplete),
		{
			Config: r.template(data),
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.assertRootStillExternallyCustomized, "azurerm_monitor_health_model.test"),
			),
		},
	})
}

func TestAccMonitorHealthModelEntity_rootMixedCaseMigration(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.rootMixedCase(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("health_state"),
		{
			Config: r.rootMixedCase(data, true),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionNoop),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("health_state"),
	})
}

func TestAccMonitorHealthModelEntity_rootOverwritePreservesSignalAggregationGroups(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_monitor_health_model_entity", "test")
	r := MonitorHealthModelEntityResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.templateWithOverwrite(data),
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.customizeRootWithAggregationGroup, "azurerm_monitor_health_model.test"),
			),
		},
		{
			Config: r.rootOverwriteOmittedAggregationGroups(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.assertRootHasAggregationGroup("agg-preserved"), "azurerm_monitor_health_model.test"),
			),
		},
		data.ImportStep("health_state", "signal_aggregation_group.0.aggregated_health_state", "signal_aggregation_group.0.unresolved_members"),
		{
			Config: r.rootOverwriteClearedAggregationGroups(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.assertRootHasNoAggregationGroups, "azurerm_monitor_health_model.test"),
			),
		},
		data.ImportStep("health_state"),
	})
}

func (r MonitorHealthModelEntityResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := entities.ParseEntityID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := cloudhealthclient.From(clients).Entities.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r MonitorHealthModelEntityResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = "%[2]s"
}

resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%[3]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"

  public_network_access_enabled = false
  shared_access_key_enabled     = false
}

resource "azurerm_monitor_health_model" "test" {
  name                = "acctest-hm-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_monitor_health_model_authentication_setting" "test" {
  name             = "acctest-as-%[1]d"
  health_model_id  = azurerm_monitor_health_model.test.id
  managed_identity = "SystemAssigned"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (r MonitorHealthModelEntityResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%d"
  health_model_id = azurerm_monitor_health_model.test.id
}
`, r.template(data), data.RandomInteger)
}

// zeroValues pins the zero-versus-absent distinction end to end. `0` is a legal, documented value
// for both `health_objective_percentage` (`FloatBetween(0, 100)`) and `degraded_threshold`, and the
// service stores both, so a post-apply plan must be empty rather than showing the value being
// re-sent. The SDK treats a zero and an omitted float alike, so `configured` switches both arguments
// between `0` and `null` to show that adding and removing the zero still reaches the service.
// `MaxNotHealthy` is used because it is the aggregation whose ordering rule allows a degraded
// threshold below the unhealthy one.
func (r MonitorHealthModelEntityResource) zeroValues(data acceptance.TestData, configured bool) string {
	value := "null"
	if configured {
		value = "0"
	}

	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  health_objective_percentage = %[3]s

  signal_group {
    dependency {
      aggregation_type    = "MaxNotHealthy"
      unit                = "Absolute"
      unhealthy_threshold = 1
      degraded_threshold  = %[3]s
    }
  }
}
`, r.template(data), data.RandomInteger, value)
}

func (r MonitorHealthModelEntityResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_health_model_entity" "import" {
  name            = azurerm_monitor_health_model_entity.test.name
  health_model_id = azurerm_monitor_health_model_entity.test.health_model_id
}
`, r.basic(data))
}

func (r MonitorHealthModelEntityResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_action_group" "test" {
  name                = "acctest-ag-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  short_name          = "acctestag"
}

resource "azurerm_monitor_health_model_entity" "test" {
  name                        = "acctest-entity-%[2]d"
  health_model_id             = azurerm_monitor_health_model.test.id
  display_name                = "Storage Account"
  health_objective_percentage = 99.9
  impact                      = "Standard"

  canvas_position {
    x = 120
    y = 480
  }

  icon {
    name = "StorageAccount"
  }

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      target_resource_id          = azurerm_storage_account.test.id
      resource_health_enabled     = true

      signal {
        name             = "availability"
        display_name     = "Availability"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Availability"
        aggregation_type = "Average"
        time_grain       = "PT5M"
        refresh_interval = "PT5M"
        data_unit        = "Percent"

        evaluation_rule {
          degraded {
            operator  = "LessThan"
            threshold = 99.9
          }

          unhealthy {
            operator  = "LessThan"
            threshold = 99
          }
        }
      }

      signal {
        name             = "throttled-requests"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Transactions"
        aggregation_type = "Total"
        time_grain       = "PT5M"
        refresh_interval = "PT5M"
        dimension_filter = "ResponseType eq 'ServerBusyError'"
        data_unit        = "Count"

        evaluation_rule {
          unhealthy {
            operator    = "Dynamic"
            sensitivity = "Medium"
          }
        }
      }
    }
  }

  alert {
    unhealthy {
      severity         = "Sev1"
      description      = "The storage account is unhealthy"
      action_group_ids = [azurerm_monitor_action_group.test.id]
    }

    degraded {
      severity         = "Sev3"
      action_group_ids = [azurerm_monitor_action_group.test.id]
    }
  }

  tags = {
    tier = "data"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) dependencyAggregation(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Data Tier"

  canvas_position {
    x = 0
    y = 240
  }

  signal_group {
    dependency {
      aggregation_type       = "MinHealthy"
      unit                   = "Percentage"
      degraded_threshold     = 80
      unhealthy_threshold    = 50
      ignore_unknown_enabled = true
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) worstOfAggregation(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Data Tier"

  canvas_position {
    x = 0
    y = 240
  }

  signal_group {
    dependency {
      aggregation_type = "WorstOf"
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) countingAggregationWithZeroThreshold(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Data Tier"

  canvas_position {
    x = 0
    y = 240
  }

  signal_group {
    dependency {
      aggregation_type    = "MaxNotHealthy"
      unit                = "Absolute"
      unhealthy_threshold = 0
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) worstOfWithThreshold(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  signal_group {
    dependency {
      aggregation_type    = "WorstOf"
      unhealthy_threshold = 50
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) countingAggregationWithoutThreshold(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  signal_group {
    dependency {
      aggregation_type = "MinHealthy"
      unit             = "Percentage"
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) countingAggregationWithoutUnit(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  signal_group {
    dependency {
      aggregation_type    = "MaxNotHealthy"
      unhealthy_threshold = 25
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) signalCoverage(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctest-law-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_monitor_workspace" "test" {
  name                = "acctest-amw-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_monitor_health_model_signal_definition" "metric" {
  name            = "acctest-sd-metric-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  azure_resource_metric {
    metric_namespace = "Microsoft.Storage/storageAccounts"
    metric_name      = "Availability"
    aggregation_type = "Average"
    time_grain       = "PT5M"
  }

  evaluation_rule {
    unhealthy {
      operator  = "LessThan"
      threshold = 99
    }
  }
}

resource "azurerm_monitor_health_model_signal_definition" "log" {
  name            = "acctest-sd-log-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  log_analytics_query {
    query_text        = "Heartbeat | summarize Total = count() by bin(TimeGenerated, 5m)"
    time_grain        = "PT5M"
    value_column_name = "Total"
  }

  evaluation_rule {
    unhealthy {
      operator  = "LessThan"
      threshold = 1
    }
  }
}

resource "azurerm_monitor_health_model_signal_definition" "prometheus" {
  name            = "acctest-sd-prom-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  prometheus_metrics_query {
    query_text = "up"
    time_grain = "PT5M"
  }

  evaluation_rule {
    unhealthy {
      operator  = "LessThan"
      threshold = 1
    }
  }
}

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Signal coverage"

  icon {
    name               = "Custom"
    custom_data_base64 = "%[3]s"
  }

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      target_resource_id          = azurerm_storage_account.test.id

      signal {
        name                   = "availability"
        metric_namespace       = "Microsoft.Storage/storageAccounts"
        metric_name            = "Availability"
        aggregation_type       = "Average"
        time_grain             = "PT5M"
        refresh_interval       = "PT5M"
        data_unit              = "Percent"
        signal_definition_name = azurerm_monitor_health_model_signal_definition.metric.name

        evaluation_rule {
          unhealthy {
            operator  = "LessThan"
            threshold = 99
          }
        }
      }
    }

    azure_log_analytics {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      log_analytics_workspace_id  = azurerm_log_analytics_workspace.test.id

      signal {
        name                   = "heartbeat"
        display_name           = "Heartbeat"
        query_text             = "Heartbeat | summarize Total = count() by bin(TimeGenerated, 5m)"
        time_grain             = "PT5M"
        value_column_name      = "Total"
        refresh_interval       = "PT5M"
        data_unit              = "Count"
        signal_definition_name = azurerm_monitor_health_model_signal_definition.log.name

        evaluation_rule {
          unhealthy {
            operator  = "LessThan"
            threshold = 1
          }
        }
      }
    }

    azure_monitor_workspace {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      monitor_workspace_id        = azurerm_monitor_workspace.test.id

      signal {
        name                   = "prometheus-up"
        display_name           = "Up"
        query_text             = "up"
        time_grain             = "PT5M"
        refresh_interval       = "PT5M"
        data_unit              = "Count"
        signal_definition_name = azurerm_monitor_health_model_signal_definition.prometheus.name

        evaluation_rule {
          unhealthy {
            operator  = "LessThan"
            threshold = 1
          }
        }
      }
    }
  }
}
`, r.template(data), data.RandomInteger, "PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiI+PGNpcmNsZSBjeD0iOCIgY3k9IjgiIHI9IjciLz48L3N2Zz4=")
}

func (r MonitorHealthModelEntityResource) refreshInterval(data acceptance.TestData, overridden bool) string {
	interval := "null"
	if overridden {
		interval = `"PT5M"`
	}

	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      target_resource_id          = azurerm_storage_account.test.id

      signal {
        name             = "availability"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Availability"
        aggregation_type = "Average"
        time_grain       = "PT5M"
        refresh_interval = %[3]s
        data_unit        = "Percent"

        evaluation_rule {
          unhealthy {
            operator  = "LessThan"
            threshold = 99
          }
        }
      }
    }
  }
}
`, r.template(data), data.RandomInteger, interval)
}

func (r MonitorHealthModelEntityResource) dynamicOperatorWithThreshold(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = "acctest-entity-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      target_resource_id          = azurerm_storage_account.test.id

      signal {
        name             = "availability"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Availability"
        aggregation_type = "Average"
        time_grain       = "PT5M"

        evaluation_rule {
          unhealthy {
            operator    = "Dynamic"
            sensitivity = "Medium"
            threshold   = 99
          }
        }
      }
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) rootComplete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_action_group" "test" {
  name                = "acctest-ag-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  short_name          = "acctestag"
}

resource "azurerm_monitor_health_model_entity" "child" {
  name            = "acctest-entity-child-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Child"
}

resource "azurerm_monitor_health_model_relationship" "test" {
  name               = "acctest-rel-%[2]d"
  health_model_id    = azurerm_monitor_health_model.test.id
  parent_entity_name = azurerm_monitor_health_model_entity.test.name
  child_entity_name  = azurerm_monitor_health_model_entity.child.name
}

resource "azurerm_monitor_health_model_entity" "test" {
  name                        = azurerm_monitor_health_model.test.root_entity_name
  health_model_id             = azurerm_monitor_health_model.test.id
  display_name                = "Workload Root"
  health_objective_percentage = 99.5
  impact                      = "Limited"

  canvas_position {
    x = 120
    y = 40
  }

  icon {
    name = "StorageAccount"
  }

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.test.name
      target_resource_id          = azurerm_storage_account.test.id
      resource_health_enabled     = true

      signal {
        name             = "availability"
        display_name     = "Availability"
        metric_namespace = "Microsoft.Storage/storageAccounts"
        metric_name      = "Availability"
        aggregation_type = "Average"
        time_grain       = "PT5M"
        refresh_interval = "PT5M"
        data_unit        = "Percent"

        evaluation_rule {
          unhealthy {
            operator  = "LessThan"
            threshold = 99
          }
        }
      }
    }

    dependency {
      aggregation_type    = "MinHealthy"
      unit                = "Percentage"
      unhealthy_threshold = 50
      degraded_threshold  = 80
    }
  }

  signal_aggregation_group {
    name    = "root-availability"
    members = ["availability"]
  }

  alert {
    unhealthy {
      severity         = "Sev1"
      description      = "Workload root is unhealthy"
      action_group_ids = [azurerm_monitor_action_group.test.id]
    }
  }

  tags = {
    tier = "root"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) rootRemoved(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_action_group" "test" {
  name                = "acctest-ag-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  short_name          = "acctestag"
}

resource "azurerm_monitor_health_model_entity" "child" {
  name            = "acctest-entity-child-%[2]d"
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Child"
}

resource "azurerm_monitor_health_model_relationship" "test" {
  name               = "acctest-rel-%[2]d"
  health_model_id    = azurerm_monitor_health_model.test.id
  parent_entity_name = azurerm_monitor_health_model.test.root_entity_name
  child_entity_name  = azurerm_monitor_health_model_entity.child.name
}
`, r.template(data), data.RandomInteger)
}

func (r MonitorHealthModelEntityResource) rootMinimal(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = azurerm_monitor_health_model.test.root_entity_name
  health_model_id = azurerm_monitor_health_model.test.id
}
`, r.template(data))
}

func (r MonitorHealthModelEntityResource) rootRequiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_monitor_health_model_entity" "import" {
  name            = azurerm_monitor_health_model_entity.test.name
  health_model_id = azurerm_monitor_health_model_entity.test.health_model_id
}
`, r.rootMinimal(data))
}

func (MonitorHealthModelEntityResource) rootEntityFromModelState(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*entities.EntityId, *entities.Entity, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	modelId, err := healthmodels.ParseHealthmodelID(state.ID)
	if err != nil {
		return nil, nil, err
	}

	rootName := strings.ToLower(modelId.HealthmodelName)
	rootId := entities.NewEntityID(modelId.SubscriptionId, modelId.ResourceGroupName, modelId.HealthmodelName, rootName)

	resp, err := cloudhealthclient.From(clients).Entities.Get(ctx, rootId)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieving root %s: %+v", rootId, err)
	}
	if resp.Model == nil || resp.Model.Properties == nil {
		return nil, nil, fmt.Errorf("retrieving root %s: missing model or properties", rootId)
	}

	return &rootId, resp.Model, nil
}

func (r MonitorHealthModelEntityResource) assertRootCustomized(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	_, model, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	p := model.Properties
	switch {
	case pointer.From(p.DisplayName) != "Workload Root":
		return fmt.Errorf("expected displayName %q before reset, got %q", "Workload Root", pointer.From(p.DisplayName))
	case p.HealthObjective == nil || *p.HealthObjective != 99.5:
		return fmt.Errorf("expected healthObjective 99.5 before reset, got %v", p.HealthObjective)
	case p.Impact == nil || *p.Impact != entities.EntityImpactLimited:
		return fmt.Errorf("expected impact Limited before reset, got %v", p.Impact)
	case p.CanvasPosition == nil || p.CanvasPosition.X != 120 || p.CanvasPosition.Y != 40:
		return fmt.Errorf("expected canvasPosition (120, 40) before reset, got %+v", p.CanvasPosition)
	case p.Icon == nil || p.Icon.IconName != "StorageAccount":
		return fmt.Errorf("expected icon StorageAccount before reset, got %+v", p.Icon)
	case p.SignalGroups == nil || p.SignalGroups.AzureResource == nil || p.SignalGroups.Dependencies == nil:
		return fmt.Errorf("expected azureResource and dependencies signalGroups before reset, got %+v", p.SignalGroups)
	case len(pointer.From(p.SignalAggregationGroups)) != 1:
		return fmt.Errorf("expected 1 signalAggregationGroup before reset, got %d", len(pointer.From(p.SignalAggregationGroups)))
	case p.Alerts == nil || p.Alerts.Unhealthy == nil:
		return fmt.Errorf("expected unhealthy alert before reset, got %+v", p.Alerts)
	case len(pointer.From(p.Tags)) != 1:
		return fmt.Errorf("expected 1 tag before reset, got %+v", pointer.From(p.Tags))
	}

	return nil
}

func (r MonitorHealthModelEntityResource) assertRootResetToDefaults(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	rootId, model, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	p := model.Properties
	switch {
	case pointer.From(p.DisplayName) != rootId.EntityName:
		return fmt.Errorf("expected reset displayName %q, got %q", rootId.EntityName, pointer.From(p.DisplayName))
	case p.CanvasPosition == nil || p.CanvasPosition.X != 0 || p.CanvasPosition.Y != 0:
		return fmt.Errorf("expected reset canvasPosition (0, 0), got %+v", p.CanvasPosition)
	case p.Impact == nil || *p.Impact != entities.EntityImpactStandard:
		return fmt.Errorf("expected reset impact Standard, got %v", p.Impact)
	case p.HealthObjective != nil:
		return fmt.Errorf("expected healthObjective cleared on reset, got %v", *p.HealthObjective)
	case p.Icon != nil:
		return fmt.Errorf("expected icon cleared on reset, got %+v", p.Icon)
	case p.SignalGroups != nil && (p.SignalGroups.AzureResource != nil || p.SignalGroups.AzureLogAnalytics != nil || p.SignalGroups.AzureMonitorWorkspace != nil || p.SignalGroups.Dependencies != nil || p.SignalGroups.External != nil):
		return fmt.Errorf("expected signalGroups cleared on reset, got %+v", p.SignalGroups)
	case len(pointer.From(p.SignalAggregationGroups)) != 0:
		return fmt.Errorf("expected signalAggregationGroups cleared on reset, got %+v", pointer.From(p.SignalAggregationGroups))
	case p.Alerts != nil && (p.Alerts.Unhealthy != nil || p.Alerts.Degraded != nil):
		return fmt.Errorf("expected alerts cleared on reset, got %+v", p.Alerts)
	case len(pointer.From(p.Tags)) != 0:
		return fmt.Errorf("expected tags cleared on reset, got %+v", pointer.From(p.Tags))
	}

	return nil
}

func (MonitorHealthModelEntityResource) assertRelationshipExists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	id, err := relationships.ParseRelationshipID(state.ID)
	if err != nil {
		return err
	}

	resp, err := cloudhealthclient.From(clients).Relationships.Get(ctx, *id)
	if err != nil {
		return fmt.Errorf("retrieving %s after root entity reset: %+v", *id, err)
	}
	if resp.Model == nil {
		return fmt.Errorf("expected %s to exist after root entity reset", *id)
	}

	return nil
}

func (r MonitorHealthModelEntityResource) customizeRootExternally(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	rootId, _, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	payload := entities.Entity{
		Properties: &entities.EntityProperties{
			DisplayName: pointer.To("External Root"),
			Impact:      pointer.To(entities.EntityImpactStandard),
			Tags:        pointer.To(map[string]string{"owner": "external"}),
		},
	}

	if err := cloudhealthclient.From(clients).Entities.CreateOrUpdateThenPoll(ctx, *rootId, payload); err != nil {
		return fmt.Errorf("customizing root %s externally: %+v", *rootId, err)
	}

	return nil
}

func (r MonitorHealthModelEntityResource) assertRootStillExternallyCustomized(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	_, model, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	if got := pointer.From(model.Properties.DisplayName); got != "External Root" {
		return fmt.Errorf("expected external displayName %q to remain intact, got %q", "External Root", got)
	}
	if got := pointer.From(model.Properties.Tags)["owner"]; got != "external" {
		return fmt.Errorf("expected external tag owner=external to remain intact, got %+v", pointer.From(model.Properties.Tags))
	}

	return nil
}

func (r MonitorHealthModelEntityResource) rootMixedCase(data acceptance.TestData, useRootEntityName bool) string {
	nameExpr := "azurerm_monitor_health_model.test.name"
	if useRootEntityName {
		nameExpr = "azurerm_monitor_health_model.test.root_entity_name"
	}

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = "%[2]s"
}

resource "azurerm_monitor_health_model" "test" {
  name                = "AccTest-HM-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_monitor_health_model_entity" "test" {
  name            = %[3]s
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Migrated Root"

  tags = {
    tier = "root"
  }
}
`, data.RandomInteger, data.Locations.Primary, nameExpr)
}

func (r MonitorHealthModelEntityResource) templateWithOverwrite(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    skip_import_check_on_create_and_allow_overwriting_existing_resources = true
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = "%[2]s"
}

resource "azurerm_monitor_health_model" "test" {
  name                = "acctest-hm-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r MonitorHealthModelEntityResource) rootOverwriteOmittedAggregationGroups(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name            = azurerm_monitor_health_model.test.root_entity_name
  health_model_id = azurerm_monitor_health_model.test.id
  display_name    = "Overwritten Root"
}
`, r.templateWithOverwrite(data))
}

func (r MonitorHealthModelEntityResource) rootOverwriteClearedAggregationGroups(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_monitor_health_model_entity" "test" {
  name                     = azurerm_monitor_health_model.test.root_entity_name
  health_model_id          = azurerm_monitor_health_model.test.id
  display_name             = "Overwritten Root"
  signal_aggregation_group = []
}
`, r.templateWithOverwrite(data))
}

func (r MonitorHealthModelEntityResource) customizeRootWithAggregationGroup(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	rootId, _, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	payload := entities.Entity{
		Properties: &entities.EntityProperties{
			DisplayName: pointer.To("External Root"),
			Impact:      pointer.To(entities.EntityImpactStandard),
			SignalAggregationGroups: &[]entities.SignalAggregationGroup{
				{
					Name:            "agg-preserved",
					AggregationType: pointer.To(entities.AggregationTypeWorstOf),
					Members:         []string{"availability"},
				},
			},
		},
	}

	if err := cloudhealthclient.From(clients).Entities.CreateOrUpdateThenPoll(ctx, *rootId, payload); err != nil {
		return fmt.Errorf("customizing root %s with aggregation group: %+v", *rootId, err)
	}

	return nil
}

func (r MonitorHealthModelEntityResource) assertRootHasAggregationGroup(expectedName string) acceptance.ClientCheckFunc {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		_, model, err := r.rootEntityFromModelState(ctx, clients, state)
		if err != nil {
			return err
		}

		groups := pointer.From(model.Properties.SignalAggregationGroups)
		if len(groups) != 1 || groups[0].Name != expectedName {
			return fmt.Errorf("expected signalAggregationGroup %q to be preserved, got %+v", expectedName, groups)
		}

		return nil
	}
}

func (r MonitorHealthModelEntityResource) assertRootHasNoAggregationGroups(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	_, model, err := r.rootEntityFromModelState(ctx, clients, state)
	if err != nil {
		return err
	}

	if groups := pointer.From(model.Properties.SignalAggregationGroups); len(groups) != 0 {
		return fmt.Errorf("expected signalAggregationGroups to be cleared, got %+v", groups)
	}

	return nil
}
