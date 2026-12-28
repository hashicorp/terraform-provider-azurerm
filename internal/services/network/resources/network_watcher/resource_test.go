// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_watcher_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkwatchers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type NetworkWatcherResource struct{}

func TestAccNetworkWatcher_sequential(t *testing.T) {
	// NOTE: this is a combined test rather than separate split out tests due to
	// Azure only being happy about provisioning one per region at once
	// (which our test suite can't easily workaround)

	// NOTE: Normally these tests can be separated to its own test cases, rather than this big composite one, since
	// we are not calling the `t.Parallel()` for each sub-test. However, currently nightly test are using the jen20/teamcity-go-test
	// which will invoke a `go test` for each test function, which effectively making them to be in parallel, even if they are intended
	// to be run in sequential.
	testCases := map[string]map[string]func(t *testing.T){
		"basic": {
			"basic":          testAccNetworkWatcher_basic,
			"requiresImport": testAccNetworkWatcher_requiresImport,
			"complete":       testAccNetworkWatcher_complete,
			"update":         testAccNetworkWatcher_update,
			"disappears":     testAccNetworkWatcher_disappears,
		},
		"DataSource": {
			"basic": testAccDataSourceNetworkWatcher_basic,
		},
		"ConnectionMonitor": {
			"addressBasic":                   testAccNetworkConnectionMonitor_addressBasic,
			"addressComplete":                testAccNetworkConnectionMonitor_addressComplete,
			"addressUpdate":                  testAccNetworkConnectionMonitor_addressUpdate,
			"vmBasic":                        testAccNetworkConnectionMonitor_vmBasic,
			"vmComplete":                     testAccNetworkConnectionMonitor_vmComplete,
			"vmUpdate":                       testAccNetworkConnectionMonitor_vmUpdate,
			"destinationUpdate":              testAccNetworkConnectionMonitor_destinationUpdate,
			"missingDestinationInvalid":      testAccNetworkConnectionMonitor_missingDestination,
			"bothDestinationsInvalid":        testAccNetworkConnectionMonitor_conflictingDestinations,
			"requiresImport":                 testAccNetworkConnectionMonitor_requiresImport,
			"httpConfiguration":              testAccNetworkConnectionMonitor_httpConfiguration,
			"icmpConfiguration":              testAccNetworkConnectionMonitor_icmpConfiguration,
			"bothAddressAndVirtualMachineId": testAccNetworkConnectionMonitor_withAddressAndVirtualMachineId,
			"updateEndpoint":                 testAccNetworkConnectionMonitor_updateEndpointIPAddressAndCoverageLevel,
		},
		"VMPacketCapture": {
			"localDisk":                  testAccVirtualMachinePacketCapture_localDisk,
			"storageAccount":             testAccVirtualMachinePacketCapture_storageAccount,
			"storageAccountAndLocalDisk": testAccVirtualMachinePacketCapture_storageAccountAndLocalDisk,
			"withFilters":                testAccVirtualMachinePacketCapture_withFilters,
			"requiresImport":             testAccVirtualMachinePacketCapture_requiresImport,
		},
		"VMSSPacketCapture": {
			"localDisk":                  testAccVirtualMachineScaleSetPacketCapture_localDisk,
			"storageAccount":             testAccVirtualMachineScaleSetPacketCapture_storageAccount,
			"storageAccountAndLocalDisk": testAccVirtualMachineScaleSetPacketCapture_storageAccountAndLocalDisk,
			"withFilters":                testAccVirtualMachineScaleSetPacketCapture_withFilters,
			"requiresImport":             testAccVirtualMachineScaleSetPacketCapture_requiresImport,
			"machineScope":               testAccVirtualMachineScaleSetPacketCapture_machineScope,
		},
		"FlowLog": {
			"basicWithVirtualNetwork": testAccNetworkWatcherFlowLog_basic,
			"basicWithSubnet":         testAccNetworkWatcherFlowLog_basicWithSubnet,
			"basicWithNIC":            testAccNetworkWatcherFlowLog_basicWithNIC,
			"requiresImport":          testAccNetworkWatcherFlowLog_requiresImport,
			"disabled":                testAccNetworkWatcherFlowLog_disabled,
			"filtering":               testAccNetworkWatcherFlowLog_filtering,
			"filteringEmpty":          testAccNetworkWatcherFlowLog_filteringEmpty,
			"recordTypes":             testAccNetworkWatcherFlowLog_recordTypes,
			"filteringCombined":       testAccNetworkWatcherFlowLog_filteringCombined,
			"reenabled":               testAccNetworkWatcherFlowLog_reenabled,
			"retentionPolicy":         testAccNetworkWatcherFlowLog_retentionPolicy,
			"updateStorageAccount":    testAccNetworkWatcherFlowLog_updateStorageAccount,
			"trafficAnalytics":        testAccNetworkWatcherFlowLog_trafficAnalytics,
			"version":                 testAccNetworkWatcherFlowLog_version,
			"location":                testAccNetworkWatcherFlowLog_location,
			"tags":                    testAccNetworkWatcherFlowLog_tags,
			"cannotCreateNewWithNSG":  testAccNetworkWatcherFlowLog_cannotCreateNewWithNSG,
			"update":                  testAccNetworkWatcherFlowLog_update,
			"list":                    testAccNetworkWatcherFlowLog_listByNetworkWatcherID,
			"identity":                testAccNetworkWatcherFlowLog_resourceIdentity,
		},
	}

	for group, m := range testCases {
		t.Run(group, func(t *testing.T) {
			for name, tc := range m {
				t.Run(name, func(t *testing.T) {
					tc(t)
				})
			}
		})
	}
}

func testAccNetworkWatcher_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_watcher", "test")
	r := NetworkWatcherResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccNetworkWatcher_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_watcher", "test")
	r := NetworkWatcherResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImportConfig(data),
			ExpectError: acceptance.RequiresImportError("azurerm_network_watcher"),
		},
	})
}

func testAccNetworkWatcher_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_watcher", "test")
	r := NetworkWatcherResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.completeConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccNetworkWatcher_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_watcher", "test")
	r := NetworkWatcherResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config: r.completeConfig(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
	})
}

func testAccNetworkWatcher_disappears(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_network_watcher", "test")
	r := NetworkWatcherResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		data.DisappearsStep(acceptance.DisappearsStepData{
			Config:       r.basicConfig,
			TestResource: r,
		}),
	})
}

func (t NetworkWatcherResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := networkwatchers.ParseNetworkWatcherID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := networkclient.From(clients).NetworkWatchers.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (NetworkWatcherResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := networkwatchers.ParseNetworkWatcherID(state.ID)
	if err != nil {
		return nil, err
	}

	if err := networkclient.From(client).NetworkWatchers.DeleteThenPoll(ctx, *id); err != nil {
		return nil, fmt.Errorf("deleting Network Watcher %q: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (NetworkWatcherResource) basicConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-watcher-%d"
  location = "%s"
}

resource "azurerm_network_watcher" "test" {
  name                = "acctestNW-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}

func (r NetworkWatcherResource) requiresImportConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_network_watcher" "import" {
  name                = azurerm_network_watcher.test.name
  location            = azurerm_network_watcher.test.location
  resource_group_name = azurerm_network_watcher.test.resource_group_name
}
`, r.basicConfig(data))
}

func (NetworkWatcherResource) completeConfig(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-watcher-%d"
  location = "%s"
}

resource "azurerm_network_watcher" "test" {
  name                = "acctestNW-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  tags = {
    "Source" = "AccTests"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
}
