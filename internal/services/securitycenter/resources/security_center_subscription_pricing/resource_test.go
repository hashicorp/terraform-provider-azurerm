// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_subscription_pricing_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2023-01-01/pricings"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	securitycenterclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/securitycenter/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// These tests require the prince tier on subscription to be `Free`
// Use ImportStep() to import existing non-free pricing tiers settings and then destroy to reset to free,
// then perform normal acceptance tests.
type SecurityCenterSubscriptionPricingResource struct{}

func TestAccSecurityCenterSubscriptionPricing_cloudPosture(t *testing.T) {
	// These tests will change pricing tier of cloud posture
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"securityCenterSubscriptionPricing": {
			"basic":          testAccSecurityCenterSubscriptionPricing_cloudPostureExtension,
			"standardToFree": testAccSecurityCenterSubscriptionPricing_cloudPostureExtensionStandardToFreeExtensions,
			"freeToStandard": testAccSecurityCenterSubscriptionPricing_cloudPostureExtensionFreeToStandardDisabledExtensions,
		},
	})
}

func TestAccSecurityCenterSubscriptionPricing_storage(t *testing.T) {
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"securityCenterSubscriptionPricing": {
			"defender": testAccSecurityCenterSubscriptionPricing_storageAccountDefender,
		},
	})
}

func TestAccSecurityCenterSubscriptionPricing_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "AppServices"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "AppServices").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "AppServices"),
			Destroy: true,
		},
		{
			Config: r.tier("Standard", "AppServices"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
			),
		},
		data.ImportStep(),
		{
			Config: r.tier("Free", "AppServices"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Free"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityCenterSubscriptionPricing_multiplePricingResources(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test_sql_servers")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.multiplePricingResources(),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "SqlServers").ID(),
			ImportStatePersist: true,
		},
		{
			Config:             r.multiplePricingResources(),
			ResourceName:       "azurerm_security_center_subscription_pricing.test_key_vaults",
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "KeyVaults").ID(),
			ImportStatePersist: true,
		},
		{
			Config:             r.multiplePricingResources(),
			ResourceName:       "azurerm_security_center_subscription_pricing.test_open_source_relational_databases",
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "OpenSourceRelationalDatabases").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.multiplePricingResources(),
			Destroy: true,
		},
		{
			Config: r.multiplePricingResources(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("SqlServers"),
				acceptance.TestCheckResourceAttr("azurerm_security_center_subscription_pricing.test_key_vaults", "tier", "Standard"),
				acceptance.TestCheckResourceAttr("azurerm_security_center_subscription_pricing.test_key_vaults", "resource_type", "KeyVaults"),
				acceptance.TestCheckResourceAttr("azurerm_security_center_subscription_pricing.test_open_source_relational_databases", "tier", "Standard"),
				acceptance.TestCheckResourceAttr("azurerm_security_center_subscription_pricing.test_open_source_relational_databases", "resource_type", "OpenSourceRelationalDatabases"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccSecurityCenterSubscriptionPricing_cosmosDbs(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "CosmosDbs"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "CosmosDbs").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "CosmosDbs"),
			Destroy: true,
		},
		{
			Config: r.tier("Standard", "CosmosDbs"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
			),
		},
		data.ImportStep(),
	})
}

func testAccSecurityCenterSubscriptionPricing_storageAccountDefender(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "StorageAccounts"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "StorageAccounts").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "StorageAccounts"),
			Destroy: true,
		},
		{
			Config: r.storageAccountDefender(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccSecurityCenterSubscriptionPricing_cloudPostureExtension(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "CloudPosture"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "CloudPosture").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "CloudPosture"),
			Destroy: true,
		},
		{
			Config: r.cloudPostureExtension(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cloudPostureExtensionUpdated(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("3"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cloudPostureExtension(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("2"),
			),
		},
	})
}

func testAccSecurityCenterSubscriptionPricing_cloudPostureExtensionFreeToStandardDisabledExtensions(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "CloudPosture"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "CloudPosture").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "CloudPosture"),
			Destroy: true,
		},
		{
			Config: r.cloudPostureFree(),
			Check: acceptance.ComposeTestCheckFunc(
				// for `free` tier it can not be checked if exist
				check.That(data.ResourceName).Key("tier").HasValue("Free"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cloudPostureStandard(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func testAccSecurityCenterSubscriptionPricing_cloudPostureExtensionStandardToFreeExtensions(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_security_center_subscription_pricing", "test")
	r := SecurityCenterSubscriptionPricingResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config:             r.tier("Free", "CloudPosture"),
			ResourceName:       data.ResourceName,
			ImportState:        true,
			ImportStateId:      pricings.NewPricingID(data.Subscriptions.Primary, "CloudPosture").ID(),
			ImportStatePersist: true,
		},
		{
			Config:  r.tier("Free", "CloudPosture"),
			Destroy: true,
		},
		{
			Config: r.cloudPostureExtension(),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tier").HasValue("Standard"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.cloudPostureFree(),
			Check: acceptance.ComposeTestCheckFunc(
				// The existence can not be checked, the Exists() takes `free` as non-exist.
				check.That(data.ResourceName).Key("tier").HasValue("Free"),
				check.That(data.ResourceName).Key("resource_type").HasValue("CloudPosture"),
				check.That(data.ResourceName).Key("extension.#").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func (SecurityCenterSubscriptionPricingResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := pricings.ParsePricingIDInsensitively(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := securitycenterclient.From(clients).PricingClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil && resp.Model.Properties != nil && resp.Model.Properties.PricingTier != pricings.PricingTierFree), nil
}

func (SecurityCenterSubscriptionPricingResource) tier(tier string, resource_type string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "%s"
  resource_type = "%s"
}
`, tier, resource_type)
}

func (SecurityCenterSubscriptionPricingResource) storageAccountDefender() string {
	return `
provider "azurerm" {
  features {}
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "Standard"
  resource_type = "StorageAccounts"
  subplan       = "DefenderForStorageV2"

  extension {
    additional_extension_properties = {
      "AutomatedResponse"              = "None"
      "BlobScanResultsOptions"         = "BlobIndexTags"
      "CapGBPerMonthPerStorageAccount" = "5000"
    }
    name = "OnUploadMalwareScanning"
  }

  extension {
    name = "SensitiveDataDiscovery"
  }
}
`
}

func (SecurityCenterSubscriptionPricingResource) cloudPostureExtension() string {
	return `
provider "azurerm" {
  features {

  }
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "Standard"
  resource_type = "CloudPosture"

  extension {
    name = "SensitiveDataDiscovery"
  }

  extension {
    name = "AgentlessVmScanning"
    additional_extension_properties = {
      ExclusionTags = "[]"
    }
  }
}
`
}

func (SecurityCenterSubscriptionPricingResource) cloudPostureExtensionUpdated() string {
	return `
provider "azurerm" {
  features {

  }
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "Standard"
  resource_type = "CloudPosture"

  extension {
    name = "ContainerRegistriesVulnerabilityAssessments"
  }

  extension {
    name = "AgentlessVmScanning"
    additional_extension_properties = {
      ExclusionTags = "[]"
    }
  }

  extension {
    name = "AgentlessDiscoveryForKubernetes"
  }
}
`
}

func (SecurityCenterSubscriptionPricingResource) cloudPostureFree() string {
	return `
provider "azurerm" {
  features {

  }
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "Free"
  resource_type = "CloudPosture"
}
`
}

// the plans used here are deliberately not managed by any other test in this file, since pricing is a subscription level singleton
func (SecurityCenterSubscriptionPricingResource) multiplePricingResources() string {
	return `
provider "azurerm" {
  features {}
}

resource "azurerm_security_center_subscription_pricing" "test_sql_servers" {
  tier          = "Standard"
  resource_type = "SqlServers"
}

resource "azurerm_security_center_subscription_pricing" "test_key_vaults" {
  tier          = "Standard"
  resource_type = "KeyVaults"
  subplan       = "PerKeyVault"
}

resource "azurerm_security_center_subscription_pricing" "test_open_source_relational_databases" {
  tier          = "Standard"
  resource_type = "OpenSourceRelationalDatabases"
}
`
}

func (SecurityCenterSubscriptionPricingResource) cloudPostureStandard() string {
	return `
provider "azurerm" {
  features {

  }
}

resource "azurerm_security_center_subscription_pricing" "test" {
  tier          = "Standard"
  resource_type = "CloudPosture"
}
`
}
