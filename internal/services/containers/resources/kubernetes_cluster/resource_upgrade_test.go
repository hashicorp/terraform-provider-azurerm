// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_cluster_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/testhelpers"
)

func TestAccKubernetesCluster_upgradeAutoScaleMinCount(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeAutoScaleMinCountConfig(data, meta.OlderKubernetesVersion, 4, 8),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeAutoScaleMinCountConfig(data, meta.OlderKubernetesVersion, 5, 8),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeControlPlane(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeControlPlaneConfig(data, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeControlPlaneConfig(data, meta.CurrentKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				// the control plane should have been upgraded but the default node pool shouldn't have been
				// TODO: confirm if we can roll the default node pool if the value is unset in the config
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeControlPlaneAndDefaultNodePoolTogether(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.CurrentKubernetesVersion, meta.CurrentKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.CurrentKubernetesVersion),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeControlPlaneAndDefaultNodePoolTwoPhase(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.CurrentKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.CurrentKubernetesVersion, meta.CurrentKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.CurrentKubernetesVersion),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeNodePoolBeforeControlPlaneFails(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			Config:      r.upgradeControlPlaneDefaultNodePoolConfig(data, meta.OlderKubernetesVersion, meta.CurrentKubernetesVersion),
			ExpectError: regexp.MustCompile(fmt.Sprintf("Node pool version %s and control plane version %s are incompatible.", meta.CurrentKubernetesVersion, meta.OlderKubernetesVersion)),
		},
	})
}

func TestAccKubernetesCluster_upgradeCustomNodePoolAfterControlPlane(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	nodePoolName := "azurerm_kubernetes_cluster_node_pool.test"
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// all on the older version
			Config: r.upgradeVersionsConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
				acceptance.TestCheckResourceAttr(nodePoolName, "orchestrator_version", meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			// upgrade the control plane
			Config: r.upgradeVersionsConfig(data, meta.CurrentKubernetesVersion, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
				acceptance.TestCheckResourceAttr(nodePoolName, "orchestrator_version", meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			// upgrade the node pool
			Config: r.upgradeVersionsConfig(data, meta.CurrentKubernetesVersion, meta.OlderKubernetesVersion, meta.CurrentKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
				acceptance.TestCheckResourceAttr(nodePoolName, "orchestrator_version", meta.CurrentKubernetesVersion),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeCustomNodePoolBeforeControlPlaneFails(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	nodePoolName := "azurerm_kubernetes_cluster_node_pool.test"
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// all on the older version
			Config: r.upgradeVersionsConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
				acceptance.TestCheckResourceAttr(nodePoolName, "orchestrator_version", meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			// upgrade the node pool
			Config:      r.upgradeVersionsConfig(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion, meta.CurrentKubernetesVersion),
			ExpectError: regexp.MustCompile("Node Pools cannot use a version of Kubernetes that is not supported on the Control Plane."),
		},
	})
}

func TestAccKubernetesCluster_upgradeControlPlaneAndAllPoolsTogetherVersionAlias(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	nodePoolName := "azurerm_kubernetes_cluster_node_pool.test"
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// all on the older version
			Config: r.upgradeVersionsConfig(data, meta.OlderKubernetesVersionAlias, meta.OlderKubernetesVersionAlias, meta.OlderKubernetesVersionAlias),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersionAlias),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersionAlias),
				check.That(nodePoolName).Key("orchestrator_version").HasValue(meta.OlderKubernetesVersionAlias),
			),
		},
		data.ImportStep(),
		{
			// upgrade control plane, default and custom node pools
			Config: r.upgradeVersionsConfig(data, meta.CurrentKubernetesVersionAlias, meta.CurrentKubernetesVersionAlias, meta.CurrentKubernetesVersionAlias),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersionAlias),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.CurrentKubernetesVersionAlias),
				check.That(nodePoolName).Key("orchestrator_version").HasValue(meta.CurrentKubernetesVersionAlias),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeControlPlaneAndAllPoolsTogetherSpot(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}
	nodePoolName := "azurerm_kubernetes_cluster_node_pool.test"
	meta := testhelpers.GetAKSTestMetadata(t, data.Locations.Primary)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// all on the older version
			Config: r.upgradeVersionsConfigSpot(data, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion, meta.OlderKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.OlderKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.OlderKubernetesVersion),
				check.That(nodePoolName).Key("orchestrator_version").HasValue(meta.OlderKubernetesVersion),
			),
		},
		data.ImportStep(),
		{
			// upgrade control plane, default and custom node pools
			Config: r.upgradeVersionsConfigSpot(data, meta.CurrentKubernetesVersion, meta.CurrentKubernetesVersion, meta.CurrentKubernetesVersion),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kubernetes_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(data.ResourceName).Key("default_node_pool.0.orchestrator_version").HasValue(meta.CurrentKubernetesVersion),
				check.That(nodePoolName).Key("orchestrator_version").HasValue(meta.CurrentKubernetesVersion),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKubernetesCluster_upgradeSettings(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_cluster", "test")
	r := KubernetesClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.upgradeSettings(data, 10, 5, "Cordon"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.upgradeSettings(data, 15, 10, "Schedule"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r KubernetesClusterResource) upgradeSettings(data acceptance.TestData, drainTimeout int, nodeSoak int, undrainableBehavior string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aks-%d"
  location = "%s"
}

resource "azurerm_kubernetes_cluster" "test" {
  name                = "acctestaks%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  dns_prefix          = "acctestaks%d"

  default_node_pool {
    name       = "default"
    node_count = 1
    vm_size    = "Standard_DS2_v2"
    upgrade_settings {
      max_surge                     = "10%%"
      drain_timeout_in_minutes      = %d
      node_soak_duration_in_minutes = %d
      undrainable_node_behavior     = %q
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
  `, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, drainTimeout, nodeSoak, undrainableBehavior)
}

func (KubernetesClusterResource) upgradeControlPlaneConfig(data acceptance.TestData, controlPlaneVersion string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aks-%d"
  location = "%s"
}

resource "azurerm_kubernetes_cluster" "test" {
  name                = "acctestaks%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  dns_prefix          = "acctestaks%d"
  kubernetes_version  = %q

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
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, controlPlaneVersion)
}

func (KubernetesClusterResource) upgradeControlPlaneDefaultNodePoolConfig(data acceptance.TestData, controlPlaneVersion, defaultNodePoolVersion string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aks-%d"
  location = "%s"
}

resource "azurerm_kubernetes_cluster" "test" {
  name                = "acctestaks%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  dns_prefix          = "acctestaks%d"
  kubernetes_version  = %q

  default_node_pool {
    name                 = "default"
    node_count           = 1
    vm_size              = "Standard_DS2_v2"
    orchestrator_version = %q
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
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, controlPlaneVersion, defaultNodePoolVersion)
}

func (r KubernetesClusterResource) upgradeVersionsConfig(data acceptance.TestData, controlPlaneVersion, defaultNodePoolVersion, customNodePoolVersion string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kubernetes_cluster_node_pool" "test" {
  name                  = "internal"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  vm_size               = "Standard_DS2_v2"
  node_count            = 1
  orchestrator_version  = %q
  upgrade_settings {
    max_surge = "10%%"
  }
}
`, r.upgradeControlPlaneDefaultNodePoolConfig(data, controlPlaneVersion, defaultNodePoolVersion), customNodePoolVersion)
}

func (r KubernetesClusterResource) upgradeVersionsConfigSpot(data acceptance.TestData, controlPlaneVersion, defaultNodePoolVersion, customNodePoolVersion string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kubernetes_cluster_node_pool" "test" {
  name                  = "internal"
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  vm_size               = "Standard_DS2_v2"
  node_count            = 1
  orchestrator_version  = %q
  priority              = "Spot"
  eviction_policy       = "Delete"
  spot_max_price        = 0.5 # high, but this is a maximum (we pay less) so ensures this won't fail
  node_labels = {
    "kubernetes.azure.com/scalesetpriority" = "spot"
  }
  node_taints = [
    "kubernetes.azure.com/scalesetpriority=spot:NoSchedule"
  ]
}
`, r.upgradeControlPlaneDefaultNodePoolConfig(data, controlPlaneVersion, defaultNodePoolVersion), customNodePoolVersion)
}

func (KubernetesClusterResource) upgradeAutoScaleMinCountConfig(data acceptance.TestData, controlPlaneVersion string, minCount int, maxCount int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aks-%d"
  location = "%s"
}

resource "azurerm_kubernetes_cluster" "test" {
  name                = "acctestaks%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  dns_prefix          = "acctestaks%d"
  kubernetes_version  = %q

  default_node_pool {
    name                 = "default"
    vm_size              = "Standard_DS2_v2"
    auto_scaling_enabled = true
    min_count            = %d
    max_count            = %d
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
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, controlPlaneVersion, minCount, maxCount)
}
