// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_profile_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/profiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CdnProfileResource struct{}

func TestAccCdnProfile_regressionTest(t *testing.T) {
	if helpers.IsCdnDeprecatedForCreation() {
		t.Skip(helpers.CreateDeprecationMessage)
	}
	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccCdnProfile_basic(t *testing.T) {
	if helpers.IsCdnDeprecatedForCreation() {
		t.Skip(helpers.CreateDeprecationMessage)
	}

	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}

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

func TestAccCdnProfile_requiresImport(t *testing.T) {
	if helpers.IsCdnDeprecatedForCreation() {
		t.Skip(helpers.CreateDeprecationMessage)
	}

	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}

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

func TestAccCdnProfile_withTags(t *testing.T) {
	if helpers.IsCdnDeprecatedForCreation() {
		t.Skip(helpers.CreateDeprecationMessage)
	}

	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withTags(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.withTagsUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCdnProfile_skuDeprecation(t *testing.T) {
	if helpers.IsCdnDeprecatedForCreation() {
		t.Skip(helpers.CreateDeprecationMessage)
	}

	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.standardAkamai(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(helpers.AkamaiDeprecationMessage),
		},
		{
			Config:      r.standardVerizon(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(helpers.VerizonDeprecationMessage),
		},
		{
			Config:      r.premiumVerizon(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(helpers.VerizonDeprecationMessage),
		},
	})
}

func TestAccCdnProfile_createShouldFail(t *testing.T) {
	if !helpers.IsCdnDeprecatedForCreation() {
		t.Skip("CDN is not deprecated for creation until October 1, 2025")
	}

	expectedError := helpers.CreateDeprecationMessage
	if helpers.IsCdnFullyRetired() {
		expectedError = helpers.FullyRetiredMessage
	}

	data := acceptance.BuildTestData(t, "azurerm_cdn_profile", "test")
	r := CdnProfileResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.basic(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expectedError),
		},
	})
}

func (r CdnProfileResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := profiles.ParseProfileID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := cdnclient.From(client).ProfilesClient.Get(ctx, id.ResourceGroupName, id.ProfileName)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving Cdn Profile %q (Resource Group %q): %+v", id.ProfileName, id.ResourceGroupName, err)
	}
	return pointer.To(true), nil
}

func (r CdnProfileResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard_Microsoft"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r CdnProfileResource) standardAkamai(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard_Akamai"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r CdnProfileResource) standardVerizon(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard_Verizon"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r CdnProfileResource) premiumVerizon(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Premium_Verizon"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r CdnProfileResource) requiresImport(data acceptance.TestData) string {
	template := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_profile" "import" {
  name                = azurerm_cdn_profile.test.name
  location            = azurerm_cdn_profile.test.location
  resource_group_name = azurerm_cdn_profile.test.resource_group_name
  sku                 = azurerm_cdn_profile.test.sku
}
`, template)
}

func (r CdnProfileResource) withTags(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard_Microsoft"

  tags = {
    environment = "Production"
    cost_center = "MSFT"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r CdnProfileResource) withTagsUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_cdn_profile" "test" {
  name                = "acctestcdnprof%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard_Microsoft"

  tags = {
    environment = "staging"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
