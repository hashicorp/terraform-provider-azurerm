// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_desktop_host_pool_registration_info_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/desktopvirtualization/2025-10-10/hostpool"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	desktopvirtualizationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/desktopvirtualization/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/desktopvirtualization/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type VirtualDesktopHostPoolRegistrationInfoResource struct{}

func TestAccVirtualDesktopHostPoolRegInfo_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_host_pool_registration_info", "test")
	r := VirtualDesktopHostPoolRegistrationInfoResource{}

	// Set the expiration times
	timeNow := time.Now().UTC()
	expirationTimeComplete := timeNow.AddDate(0, 0, 2).Format(time.RFC3339)

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, expirationTimeComplete),
		},
	}, "")
}

func TestAccVirtualDesktopHostPoolRegInfo_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_host_pool_registration_info", "test")
	r := VirtualDesktopHostPoolRegistrationInfoResource{}

	// Set the expiration times
	timeNow := time.Now().UTC()
	expirationTime := timeNow.AddDate(0, 0, 1).Format(time.RFC3339)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, expirationTime),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("token").Exists(),
			),
		},
		data.ImportStep(),
	})
}

func TestAccVirtualDesktopHostPoolRegInfo_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_host_pool_registration_info", "test")
	r := VirtualDesktopHostPoolRegistrationInfoResource{}

	// Set the expiration times
	timeNow := time.Now().UTC()
	expirationTimeBasic := timeNow.AddDate(0, 0, 1).Format(time.RFC3339)
	expirationTimeComplete := timeNow.AddDate(0, 0, 2).Format(time.RFC3339)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, expirationTimeBasic),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("token").Exists(),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data, expirationTimeComplete),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("token").Exists(),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data, expirationTimeBasic),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("token").Exists(),
			),
		},
		data.ImportStep(),
	})
}

func (VirtualDesktopHostPoolRegistrationInfoResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.HostPoolRegistrationInfoID(state.ID)
	if err != nil {
		return nil, err
	}

	hostPoolId := hostpool.NewHostPoolID(id.SubscriptionId, id.ResourceGroup, id.HostPoolName)

	resp, err := desktopvirtualizationclient.From(clients).HostPoolsClient.Get(ctx, hostPoolId)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", hostPoolId, err)
	}
	exists := false
	if model := resp.Model; model != nil {
		if info := model.Properties.RegistrationInfo; info != nil {
			exists = info.Token != nil && len(*info.Token) > 0
		}
	}
	return pointer.To(exists), nil
}

func (VirtualDesktopHostPoolRegistrationInfoResource) basic(data acceptance.TestData, expirationDate string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-vdesktop-%d"
  location = "%s"
}

resource "azurerm_virtual_desktop_host_pool" "test" {
  name                 = "acctestHP%s"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  type                 = "Pooled"
  validate_environment = true
  load_balancer_type   = "BreadthFirst"

}

resource "azurerm_virtual_desktop_host_pool_registration_info" "test" {
  hostpool_id     = azurerm_virtual_desktop_host_pool.test.id
  expiration_date = "%s"
}


`, data.RandomInteger, data.Locations.Secondary, data.RandomString, expirationDate)
}

func (VirtualDesktopHostPoolRegistrationInfoResource) complete(data acceptance.TestData, expirationDate string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-vdesktop-%d"
  location = "%s"
}

resource "azurerm_virtual_desktop_host_pool" "test" {
  name                 = "acctestHP%s"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  type                 = "Pooled"
  validate_environment = true
  load_balancer_type   = "BreadthFirst"

}

resource "azurerm_virtual_desktop_host_pool_registration_info" "test" {
  hostpool_id     = azurerm_virtual_desktop_host_pool.test.id
  expiration_date = "%s"
}

`, data.RandomInteger, data.Locations.Secondary, data.RandomString, expirationDate)
}
