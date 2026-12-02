// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_security_perimeter_association_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecurityperimeterassociations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkmanagerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/networkmanager/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkSecurityPerimeterAssociationResource struct{}

func TestAccNetworkSecurityPerimeterAssociation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_security_perimeter_association", "test")
	r := NetworkSecurityPerimeterAssociationResource{}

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

func TestAccNetworkSecurityPerimeterAssociation_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_security_perimeter_association", "test")
	r := NetworkSecurityPerimeterAssociationResource{}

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

func TestAccNetworkSecurityPerimeterAssociation_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_security_perimeter_association", "test")
	r := NetworkSecurityPerimeterAssociationResource{}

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
	})
}

func TestAccNetworkSecurityPerimeterAssociation_surfacesAsynchronousFailure(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_security_perimeter_association", "test")
	r := NetworkSecurityPerimeterAssociationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.withObjectReplication(data),
			ExpectError: regexp.MustCompile(`(?i)object replication policy`),
		},
	})
}

func (NetworkSecurityPerimeterAssociationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := networksecurityperimeterassociations.ParseResourceAssociationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := networkmanagerclient.From(client).NetworkSecurityPerimeterAssociationsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (NetworkSecurityPerimeterAssociationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_network_security_perimeter" "test" {
  name                = "acctestNsp-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
}

resource "azurerm_network_security_perimeter_profile" "test" {
  name                          = "acctestProfile-%d"
  network_security_perimeter_id = azurerm_network_security_perimeter.test.id
}

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctestLAW"
  location            = azurerm_network_security_perimeter.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_network_security_perimeter_association" "test" {
  name                                  = "acctestassoc-%d"
  network_security_perimeter_profile_id = azurerm_network_security_perimeter_profile.test.id
  resource_id                           = azurerm_log_analytics_workspace.test.id

  access_mode = "Learning"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r NetworkSecurityPerimeterAssociationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_security_perimeter_association" "import" {
  name                                  = azurerm_network_security_perimeter_association.test.name
  network_security_perimeter_profile_id = azurerm_network_security_perimeter_association.test.network_security_perimeter_profile_id
  resource_id                           = azurerm_network_security_perimeter_association.test.resource_id

  access_mode = azurerm_network_security_perimeter_association.test.access_mode
}
`, r.basic(data))
}

func (NetworkSecurityPerimeterAssociationResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_network_security_perimeter" "test" {
  name                = "acctestNsp-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
}

resource "azurerm_network_security_perimeter_profile" "test" {
  name                          = "acctestProfile-%d"
  network_security_perimeter_id = azurerm_network_security_perimeter.test.id
}

resource "azurerm_log_analytics_workspace" "test" {
  name                = "acctestLAW"
  location            = azurerm_network_security_perimeter.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_network_security_perimeter_association" "test" {
  name                                  = "acctestassoc-%d"
  network_security_perimeter_profile_id = azurerm_network_security_perimeter_profile.test.id
  resource_id                           = azurerm_log_analytics_workspace.test.id

  access_mode = "Enforced"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (NetworkSecurityPerimeterAssociationResource) withObjectReplication(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_network_security_perimeter" "test" {
  name                = "acctestNsp-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_network_security_perimeter_profile" "test" {
  name                          = "acctestProfile-%[1]d"
  network_security_perimeter_id = azurerm_network_security_perimeter.test.id
}

resource "azurerm_storage_account" "source" {
  name                     = "acctestsrc%[3]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"

  blob_properties {
    versioning_enabled  = true
    change_feed_enabled = true
  }
}

resource "azurerm_storage_container" "source" {
  name                  = "source"
  storage_account_id    = azurerm_storage_account.source.id
  container_access_type = "private"
}

resource "azurerm_storage_account" "destination" {
  name                     = "acctestdst%[3]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"

  blob_properties {
    versioning_enabled  = true
    change_feed_enabled = true
  }
}

resource "azurerm_storage_container" "destination" {
  name                  = "destination"
  storage_account_id    = azurerm_storage_account.destination.id
  container_access_type = "private"
}

resource "azurerm_storage_object_replication" "test" {
  source_storage_account_id      = azurerm_storage_account.source.id
  destination_storage_account_id = azurerm_storage_account.destination.id

  rules {
    source_container_name      = azurerm_storage_container.source.name
    destination_container_name = azurerm_storage_container.destination.name
  }
}

resource "azurerm_network_security_perimeter_association" "test" {
  name                                  = "acctestassoc-%[1]d"
  network_security_perimeter_profile_id = azurerm_network_security_perimeter_profile.test.id
  resource_id                           = azurerm_storage_account.source.id
  access_mode                           = "Learning"

  # The association PUT is accepted before Azure asynchronously rejects storage
  # accounts that use object replication, so this dependency preserves that order.
  depends_on = [azurerm_storage_object_replication.test]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
