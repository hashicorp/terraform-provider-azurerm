// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package private_dns_ptr_record_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/privatedns/2024-06-01/privatedns"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	privatednsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/privatedns/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type PrivateDnsPtrRecordResource struct{}

func TestAccPrivateDnsPtrRecord_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_private_dns_ptr_record", "test")
	r := PrivateDnsPtrRecordResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccPrivateDnsPtrRecord_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_private_dns_ptr_record", "test")
	r := PrivateDnsPtrRecordResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("fqdn").Exists(),
			),
		},
		data.ImportStep(),
	})
}

func TestAccPrivateDnsPtrRecord_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_private_dns_ptr_record", "test")
	r := PrivateDnsPtrRecordResource{}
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

func TestAccPrivateDnsPtrRecord_updateRecords(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_private_dns_ptr_record", "test")
	r := PrivateDnsPtrRecordResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("records.#").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.updateRecords(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("records.#").HasValue("3"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccPrivateDnsPtrRecord_withTags(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_private_dns_ptr_record", "test")
	r := PrivateDnsPtrRecordResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withTags(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tags.%").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.withTagsUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tags.%").HasValue("1"),
			),
		},
		data.ImportStep(),
	})
}

func (r PrivateDnsPtrRecordResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := privatedns.ParseRecordTypeID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := privatednsclient.From(clients).RecordSetsClient.RecordSetsGet(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading Private DNS PTR Record (%s): %+v", id.String(), err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (PrivateDnsPtrRecordResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_private_dns_zone" "test" {
  name                = "%[1]d.0.10.in-addr.arpa"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_private_dns_ptr_record" "test" {
  name                = "%[1]d"
  private_dns_zone_id = azurerm_private_dns_zone.test.id
  ttl                 = 300
  records             = ["test.contoso.com", "test2.contoso.com"]
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r PrivateDnsPtrRecordResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_private_dns_ptr_record" "import" {
  name                = azurerm_private_dns_ptr_record.test.name
  private_dns_zone_id = azurerm_private_dns_ptr_record.test.private_dns_zone_id
  ttl                 = 300
  records             = ["test.contoso.com", "test2.contoso.com"]
}
`, r.basic(data))
}

func (PrivateDnsPtrRecordResource) updateRecords(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_private_dns_zone" "test" {
  name                = "%[1]d.0.10.in-addr.arpa"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_private_dns_ptr_record" "test" {
  name                = "%[1]d"
  private_dns_zone_id = azurerm_private_dns_zone.test.id
  ttl                 = 300
  records             = ["test.contoso.com", "test2.contoso.com", "test3.contoso.com"]
}
`, data.RandomInteger, data.Locations.Primary)
}

func (PrivateDnsPtrRecordResource) withTags(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_private_dns_zone" "test" {
  name                = "%[1]d.0.10.in-addr.arpa"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_private_dns_ptr_record" "test" {
  name                = "%[1]d"
  private_dns_zone_id = azurerm_private_dns_zone.test.id
  ttl                 = 300
  records             = ["test.contoso.com", "test2.contoso.com"]

  tags = {
    environment = "Production"
    cost_center = "MSFT"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (PrivateDnsPtrRecordResource) withTagsUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_private_dns_zone" "test" {
  name                = "%[1]d.0.10.in-addr.arpa"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_private_dns_ptr_record" "test" {
  name                = "%[1]d"
  private_dns_zone_id = azurerm_private_dns_zone.test.id
  ttl                 = 300
  records             = ["test.contoso.com", "test2.contoso.com"]

  tags = {
    environment = "staging"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
