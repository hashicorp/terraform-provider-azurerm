// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package graph_services_account_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/graphservices/2023-04-13/graphservicesprods"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	graphservicesclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/graphservices/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func TestAccGraphServicesAccount_sequential(t *testing.T) {
	// NOTE: this is a combined test rather than separate split out tests due to
	// the account need a pre-existing AD application, here we use the service principal.
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"account": {
			"basic":          testAccGraphServicesAccount_basic,
			"update":         testAccGraphServicesAccount_update,
			"complete":       testAccGraphServicesAccount_complete,
			"requiresImport": testAccGraphServicesAccount_requiresImport,
			"regression":     testAccGraphServicesAccount_regressionTest,
		},
	})
}

type GraphServicesAccountResource struct{}

func testAccGraphServicesAccount_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_graph_services_account", "test")
	r := GraphServicesAccountResource{}

	data.ResourceSequentialRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func testAccGraphServicesAccount_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_graph_services_account", "test")
	r := GraphServicesAccountResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccGraphServicesAccount_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_graph_services_account", "test")
	r := GraphServicesAccountResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func testAccGraphServicesAccount_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_graph_services_account", "test")
	r := GraphServicesAccountResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccGraphServicesAccount_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_graph_services_account", "test")
	r := GraphServicesAccountResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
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

func (r GraphServicesAccountResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := graphservicesprods.ParseAccountID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := graphservicesclient.From(clients).V20230413.Graphservicesprods.AccountsGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r GraphServicesAccountResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_graph_services_account" "test" {
  name                = "acctesta-%[2]d"
  application_id      = "%[3]s"
  resource_group_name = azurerm_resource_group.test.name
}
`, r.template(data), data.RandomInteger, os.Getenv("ARM_CLIENT_ID"))
}

func (r GraphServicesAccountResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_graph_services_account" "import" {
  application_id      = azurerm_graph_services_account.test.application_id
  name                = azurerm_graph_services_account.test.name
  resource_group_name = azurerm_graph_services_account.test.resource_group_name
}
`, r.basic(data))
}

func (r GraphServicesAccountResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_graph_services_account" "test" {
  name                = "acctesta-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  application_id      = "%[3]s"
  tags = {
    environment = "terraform-acctests"
    some_key    = "some-value"
  }
}
`, r.template(data), data.RandomInteger, os.Getenv("ARM_CLIENT_ID"))
}

func (r GraphServicesAccountResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azuread" {}

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestrg-graph-%d"
  location = %q
}
`, data.RandomInteger, data.Locations.Primary)
}
