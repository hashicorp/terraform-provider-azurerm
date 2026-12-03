// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_policy_fragment_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/policyfragment"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApiManagementPolicyFragmentResource struct{}

func TestAccApiManagementPolicyFragment_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_policy_fragment", "test")
	r := ApiManagementPolicyFragmentResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccApiManagementPolicyFragment_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_policy_fragment", "test")
	r := ApiManagementPolicyFragmentResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("description").HasValue("Some descriptive text"),
				check.That(data.ResourceName).Key("format").HasValue("xml"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApiManagementPolicyFragment_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_policy_fragment", "test")
	r := ApiManagementPolicyFragmentResource{}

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

func TestAccApiManagementPolicyFragment_updateDescriptionAndFormat(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_policy_fragment", "test")
	r := ApiManagementPolicyFragmentResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("description").HasValue("Some descriptive text"),
				check.That(data.ResourceName).Key("format").HasValue("xml"),
			),
		},
		data.ImportStep(),
		{ // azignore:AZT012 - the import reads the policy as `xml`, so `rawxml` would not match
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("description").HasValue("Some descriptive text which is updated"),
				check.That(data.ResourceName).Key("format").HasValue("rawxml"),
			),
		},
		// `data.ImportStep()` must be omitted for this test because of the behaviour of the API and the import function
	})
}

func TestAccApiManagementPolicyFragment_rawxml(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_policy_fragment", "test")
	r := ApiManagementPolicyFragmentResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - the import reads the policy as `xml`, so `rawxml` would not match
			Config: r.rawxml(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("format").HasValue("rawxml"),
			),
		},
		// `data.ImportStep()` must be omitted for this test because of the behaviour of the API and the import function
	})
}

func (ApiManagementPolicyFragmentResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := policyfragment.ParsePolicyFragmentID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := apimanagementclient.From(clients).PolicyFragmentClient.Get(ctx, *id, policyfragment.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r ApiManagementPolicyFragmentResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_policy_fragment" "test" {
  api_management_id = azurerm_api_management.test.id
  name              = azurerm_api_management.test.name
  description       = "Some descriptive text"
  value             = file("testdata/api_management_policy_fragment_test_xml.xml")
}
`, r.template(data))
}

func (r ApiManagementPolicyFragmentResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_policy_fragment" "import" {
  api_management_id = azurerm_api_management_policy_fragment.test.api_management_id
  name              = azurerm_api_management_policy_fragment.test.name
  description       = azurerm_api_management_policy_fragment.test.description
  value             = azurerm_api_management_policy_fragment.test.value
}
`, r.basic(data))
}

func (r ApiManagementPolicyFragmentResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_policy_fragment" "test" {
  api_management_id = azurerm_api_management.test.id
  name              = azurerm_api_management.test.name
  description       = "Some descriptive text which is updated"
  value             = file("testdata/api_management_policy_fragment_test_xml.xml")
  format            = "rawxml"
}
`, r.template(data))
}

func (r ApiManagementPolicyFragmentResource) rawxml(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_policy_fragment" "test" {
  api_management_id = azurerm_api_management.test.id
  name              = azurerm_api_management.test.name
  description       = "Some descriptive text"
  format            = "rawxml"
  value             = file("testdata/api_management_policy_fragment_test_rawxml.xml")
}
`, r.template(data))
}

func (ApiManagementPolicyFragmentResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_api_management" "test" {
  name                = "acctestAM-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  publisher_name      = "pub1"
  publisher_email     = "pub1@email.com"
  sku_name            = "Consumption_0"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
