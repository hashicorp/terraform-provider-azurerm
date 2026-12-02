// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_disk_sas_token_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ManagedDiskSASTokenResource struct{}

func TestAccManagedDiskSASToken_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_disk_sas_token", "test")
	r := ManagedDiskSASTokenResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccManagedDiskSASToken_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_disk_sas_token", "test")
	r := ManagedDiskSASTokenResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - the token is not read back, so an import has nothing to compare
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
	})
}

func (t ManagedDiskSASTokenResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseManagedDiskID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := computeclient.From(clients).DisksClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving Compute Disk Export status %q", id.String())
	}

	if string(*resp.Model.Properties.DiskState) != "ActiveSAS" {
		return nil, fmt.Errorf("Disk SAS token %s (resource group %s) was not active", id.DiskName, id.ResourceGroupName)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r ManagedDiskSASTokenResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-revokedisk-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestsads%s"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "1"
}

resource "azurerm_managed_disk_sas_token" "test" {
  managed_disk_id     = azurerm_managed_disk.test.id
  duration_in_seconds = 300
  access_level        = "Read"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
