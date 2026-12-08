// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmanagednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KubernetesFleetManagedNamespaceResource struct{}

func TestAccKubernetesFleetManagedNamespace_update(t *testing.T) {
	fleetID := os.Getenv("ARM_TEST_KUBERNETES_FLEET_WITH_HUB_ID")
	location := os.Getenv("ARM_TEST_KUBERNETES_FLEET_WITH_HUB_LOCATION")
	if fleetID == "" || location == "" {
		t.Skip("ARM_TEST_KUBERNETES_FLEET_WITH_HUB_ID and ARM_TEST_KUBERNETES_FLEET_WITH_HUB_LOCATION are required")
	}
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_managed_namespace", "test")
	r := KubernetesFleetManagedNamespaceResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.config(data, fleetID, location, "test", ""),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("labels.environment").HasValue("test"),
			),
		},
		data.ImportStep(),
		{
			Config: r.config(data, fleetID, location, "production", `
  placement_selector {
    match_labels = { environment = "production" }
  }
  default_resource_quota {
    cpu_limit = "2"
  }`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("labels.environment").HasValue("production"),
				check.That(data.ResourceName).Key("placement_selector.0.match_labels.environment").HasValue("production"),
				check.That(data.ResourceName).Key("default_resource_quota.0.cpu_limit").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.config(data, fleetID, location, "test", ""),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("placement_type").HasValue("PickAll"),
				check.That(data.ResourceName).Key("placement_selector.#").HasValue("0"),
				check.That(data.ResourceName).Key("default_resource_quota.#").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func (KubernetesFleetManagedNamespaceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := fleetmanagednamespaces.ParseManagedNamespaceID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := containersclient.From(clients).FleetManagedNamespacesClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r KubernetesFleetManagedNamespaceResource) basic(data acceptance.TestData) string {
	return r.config(data, os.Getenv("ARM_TEST_KUBERNETES_FLEET_WITH_HUB_ID"), os.Getenv("ARM_TEST_KUBERNETES_FLEET_WITH_HUB_LOCATION"), "test", "")
}

func (KubernetesFleetManagedNamespaceResource) config(data acceptance.TestData, fleetID, location, label, extras string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_kubernetes_fleet_managed_namespace" "test" {
  name                        = "acctest-ns-%[1]d"
  kubernetes_fleet_manager_id = %[2]q
  location                    = %[3]q
  adoption_policy             = "Never"
  delete_policy               = "Keep"
  labels = {
    environment = %[4]q
  }
  %[5]s
}
`, data.RandomInteger, fleetID, location, label, extras)
}
