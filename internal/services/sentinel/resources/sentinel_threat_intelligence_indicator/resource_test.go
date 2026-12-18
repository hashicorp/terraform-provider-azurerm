// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinel_threat_intelligence_indicator_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/securityinsights/2022-10-01-preview/threatintelligence"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	sentinelclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/sentinel/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SentinelThreatIntelligenceIndicatorResource struct{}

func TestAccSecurityInsightsIndicator_basicDomainName(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "domain-name", "test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityInsightsIndicator_basicFile(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "file", "MD5:78ecc5c05cd8b79af480df2f8fba0b9d"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityInsightsIndicator_basicIpV4(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "ipv4-addr", "1.1.1.1"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityInsightsIndicator_basicIpV6(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "ipv6-addr", "::1"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityInsightsIndicator_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, "domain-name", "test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccSecurityInsightsIndicator_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, "domain-name", "test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityInsightsIndicator_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_sentinel_threat_intelligence_indicator", "test")
	r := SentinelThreatIntelligenceIndicatorResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, "domain-name", "test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data, "domain-name", "test.com"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("confidence").HasValue("10"),
				check.That(data.ResourceName).Key("tags.0").HasValue("updated-tags"),
			),
		},
		data.ImportStep(),
	})
}

func (r SentinelThreatIntelligenceIndicatorResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := threatintelligence.ParseIndicatorID(state.ID)
	if err != nil {
		return nil, err
	}

	client := sentinelclient.From(clients).ThreatIntelligenceClient
	resp, err := client.IndicatorGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r SentinelThreatIntelligenceIndicatorResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = "%[2]s"
}

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctestLAW-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_sentinel_log_analytics_workspace_onboarding" "test" {
  workspace_id = azurerm_log_analytics_workspace.test.id
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r SentinelThreatIntelligenceIndicatorResource) basic(data acceptance.TestData, patternType string, pattern string) string {
	return fmt.Sprintf(`
				%s

resource "azurerm_sentinel_threat_intelligence_indicator" "test" {
  workspace_id      = azurerm_log_analytics_workspace.test.id
  pattern_type      = "%s"
  pattern           = "%s"
  source            = "Microsoft Sentinel"
  validate_from_utc = "2022-12-14T16:00:00Z"
  display_name      = "test"

  depends_on = [azurerm_sentinel_log_analytics_workspace_onboarding.test]
}
`, r.template(data), patternType, pattern)
}

func (r SentinelThreatIntelligenceIndicatorResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data, "domain-name", "test.com")
	return fmt.Sprintf(`
			%s

resource "azurerm_sentinel_threat_intelligence_indicator" "import" {
  workspace_id      = azurerm_sentinel_threat_intelligence_indicator.test.workspace_id
  pattern_type      = azurerm_sentinel_threat_intelligence_indicator.test.pattern_type
  pattern           = azurerm_sentinel_threat_intelligence_indicator.test.pattern
  source            = azurerm_sentinel_threat_intelligence_indicator.test.source
  validate_from_utc = azurerm_sentinel_threat_intelligence_indicator.test.validate_from_utc
  display_name      = azurerm_sentinel_threat_intelligence_indicator.test.display_name
}
`, config)
}

func (r SentinelThreatIntelligenceIndicatorResource) complete(data acceptance.TestData, patternType string, pattern string) string {
	return fmt.Sprintf(`
			%s

resource "azurerm_sentinel_threat_intelligence_indicator" "test" {
  workspace_id    = azurerm_log_analytics_workspace.test.id
  pattern_type    = "%s"
  pattern         = "%s"
  confidence      = 5
  created_by      = "testcraeted@microsoft.com"
  description     = "test indicator"
  display_name    = "test"
  language        = "en"
  pattern_version = 1
  revoked         = true
  tags            = ["test-tags"]
  kill_chain_phase {
    name = "testtest"
  }
  external_reference {
    description = "test-external"
    source_name = "test-sourcename"
  }
  granular_marking {
    language = "en"
  }
  source            = "test Sentinel"
  validate_from_utc = "2022-12-14T16:00:00Z"

  depends_on = [azurerm_sentinel_log_analytics_workspace_onboarding.test]
}
`, r.template(data), patternType, pattern)
}

func (r SentinelThreatIntelligenceIndicatorResource) update(data acceptance.TestData, patternType string, pattern string) string {
	return fmt.Sprintf(`
			%s

resource "azurerm_sentinel_threat_intelligence_indicator" "test" {
  workspace_id    = azurerm_log_analytics_workspace.test.id
  pattern_type    = "%s"
  pattern         = "%s"
  confidence      = 10
  created_by      = "testcraeted@microsoft.com"
  description     = "test indicator"
  display_name    = "test"
  language        = "en"
  pattern_version = 1
  revoked         = true
  tags            = ["updated-tags"]
  kill_chain_phase {
    name = "testtest"
  }
  external_reference {
    description = "test-external"
    source_name = "test-sourcename"
  }
  granular_marking {
    language = "en"
  }
  source            = "test Sentinel"
  validate_from_utc = "2022-12-14T16:00:00Z"

  depends_on = [azurerm_sentinel_log_analytics_workspace_onboarding.test]
}
`, r.template(data), patternType, pattern)
}
