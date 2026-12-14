// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KubernetesManagedNamespaceResource struct{}

func TestAccKubernetesManagedNamespace_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_managed_namespace", "test")
	r := KubernetesManagedNamespaceResource{}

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

func TestAccKubernetesManagedNamespace_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_managed_namespace", "test")
	r := KubernetesManagedNamespaceResource{}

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

func TestAccKubernetesManagedNamespace_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_managed_namespace", "test")
	r := KubernetesManagedNamespaceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r KubernetesManagedNamespaceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := managednamespaces.ParseManagedNamespaceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := containersclient.From(clients).KubernetesManagedNamespacesClient.Get(ctx, *id)

	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r KubernetesManagedNamespaceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_kubernetes_managed_namespace" "test" {
  name                  = "acctestns%[2]d"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  location              = azurerm_resource_group.test.location

  resource_quota {
    cpu_request    = "1000m"
    cpu_limit      = "2000m"
    memory_request = "1Gi"
    memory_limit   = "2Gi"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r KubernetesManagedNamespaceResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_kubernetes_managed_namespace" "test" {
  name                  = "acctestns%[2]d"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  location              = azurerm_resource_group.test.location


  resource_quota {
    cpu_request    = "2000m"
    cpu_limit      = "4000m"
    memory_request = "2Gi"
    memory_limit   = "4Gi"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r KubernetesManagedNamespaceResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_kubernetes_managed_namespace" "test" {
  name                  = "acctestns%[2]d"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  location              = azurerm_resource_group.test.location
  adoption_policy       = "Never"
  delete_policy         = "Delete"

  annotations = {
    purpose = "acctest"
  }

  network_policy {
    egress  = "AllowAll"
    ingress = "AllowSameNamespace"
  }

  resource_quota {
    cpu_request    = "1000m"
    cpu_limit      = "2000m"
    memory_request = "1Gi"
    memory_limit   = "2Gi"
  }

  tags = {
    environment = "test"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r KubernetesManagedNamespaceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_kubernetes_cluster" "test" {
  name                = "acctestaks%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  dns_prefix          = "acctestaks%[1]d"

  default_node_pool {
    name       = "default"
    node_count = 1
    vm_size    = "Standard_DS2_v2"
    upgrade_settings {
      max_surge = "10%%"
    }
  }

  node_provisioning_profile {
    mode               = "Manual"
    default_node_pools = "Auto"
  }

  identity {
    type = "SystemAssigned"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
