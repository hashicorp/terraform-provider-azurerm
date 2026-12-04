// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgrid_partner_registration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventgrid/2025-02-15/partnerregistrations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	eventgridclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventgrid/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type EventgridPartnerRegistrationResource struct{}

func TestAccEventGridPartnerRegistration_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventgrid_partner_registration", "test")
	r := EventgridPartnerRegistrationResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccEventGridPartnerRegistration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventgrid_partner_registration", "test")
	r := EventgridPartnerRegistrationResource{}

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

func TestAccEventGridPartnerRegistration_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventgrid_partner_registration", "test")
	r := EventgridPartnerRegistrationResource{}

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

func TestAccEventGridPartnerRegistration_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventgrid_partner_registration", "test")
	r := EventgridPartnerRegistrationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (EventgridPartnerRegistrationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := partnerregistrations.ParsePartnerRegistrationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := eventgridclient.From(client).PartnerRegistrations.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r EventgridPartnerRegistrationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_eventgrid_partner_registration" "test" {
  name                = "acctestPartnerReg-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  tags                = { "environment" = "test" }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r EventgridPartnerRegistrationResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_eventgrid_partner_registration" "test" {
  name                = "acctestPartnerReg-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  tags                = { "environment" = "updated", "foo" = "bar" }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r EventgridPartnerRegistrationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_eventgrid_partner_registration" "import" {
  name                = azurerm_eventgrid_partner_registration.test.name
  resource_group_name = azurerm_eventgrid_partner_registration.test.resource_group_name
  tags                = { "environment" = "test" }
}
`, r.basic(data))
}
