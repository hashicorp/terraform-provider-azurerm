// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/autoupgradeprofiles"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KubernetesFleetAutoUpgradeProfileResource struct{}

func TestAccKubernetesFleetAutoUpgradeProfile_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_auto_upgrade_profile", "test")
	r := KubernetesFleetAutoUpgradeProfileResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.config(data, "Stable", false, "Latest"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("channel").HasValue("Stable"),
			),
		},
		data.ImportStep(),
		{
			Config: r.config(data, "Rapid", true, "Consistent"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("channel").HasValue("Rapid"),
				check.That(data.ResourceName).Key("disabled").HasValue("true"),
				check.That(data.ResourceName).Key("node_image_selection").HasValue("Consistent"),
			),
		},
		data.ImportStep(),
		{
			Config: r.config(data, "Stable", false, "Latest"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("disabled").HasValue("false"),
			),
		},
		data.ImportStep(),
	})
}

func (KubernetesFleetAutoUpgradeProfileResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := autoupgradeprofiles.ParseAutoUpgradeProfileID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := containersclient.From(clients).FleetAutoUpgradeProfilesClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r KubernetesFleetAutoUpgradeProfileResource) basic(data acceptance.TestData) string {
	return r.config(data, "Stable", false, "Latest")
}

func (KubernetesFleetAutoUpgradeProfileResource) config(data acceptance.TestData, channel string, disabled bool, nodeImage string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctest-rg-%[1]d"
  location = %[2]q
}

resource "azurerm_kubernetes_fleet_manager" "test" {
  name                = "acctestfleet-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_kubernetes_fleet_auto_upgrade_profile" "test" {
  name                        = "acctestprofile-%[1]d"
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
  channel                     = %[3]q
  disabled                    = %[4]t
  node_image_selection        = %[5]q
}
`, data.RandomInteger, data.Locations.Primary, channel, disabled, nodeImage)
}
