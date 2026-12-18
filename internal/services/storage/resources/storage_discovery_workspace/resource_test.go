// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_discovery_workspace_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagediscovery/2025-09-01/storagediscoveryworkspaces"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type StorageDiscoveryWorkspaceResource struct{}

func TestAccStorageDiscoveryWorkspace_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_discovery_workspace", "test")
	r := StorageDiscoveryWorkspaceResource{}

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

func TestAccStorageDiscoveryWorkspace_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_discovery_workspace", "test")
	r := StorageDiscoveryWorkspaceResource{}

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

func TestAccStorageDiscoveryWorkspace_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_discovery_workspace", "test")
	r := StorageDiscoveryWorkspaceResource{}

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

func TestAccStorageDiscoveryWorkspace_resourceGroupRoots(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_discovery_workspace", "test")
	r := StorageDiscoveryWorkspaceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.resourceGroupRoots(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccStorageDiscoveryWorkspace_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_discovery_workspace", "test")
	r := StorageDiscoveryWorkspaceResource{}

	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("scope.#").HasValue("1"),
				check.That(data.ResourceName).Key("sku").HasValue("Standard"),
				check.That(data.ResourceName).Key("workspace_roots.#").HasValue("1"),
			),
		},
		data.ImportStep(),
		{
			Config: r.updateComplete(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("scope.#").HasValue("3"),
				check.That(data.ResourceName).Key("sku").HasValue("Free"),
				check.That(data.ResourceName).Key("workspace_roots.#").HasValue("1"),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("scope.#").HasValue("1"),
				check.That(data.ResourceName).Key("sku").HasValue("Standard"),
			),
		},
		data.ImportStep(),
		{
			Config: r.updateScopeProperties(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("scope.#").HasValue("1"),
				check.That(data.ResourceName).Key("sku").HasValue("Standard"),
				check.That(data.ResourceName).Key("workspace_roots.#").HasValue("1"),
			),
		},
		data.ImportStep(),
	})
}

func (r StorageDiscoveryWorkspaceResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := storagediscoveryworkspaces.ParseProviderStorageDiscoveryWorkspaceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := storageclient.From(client).StorageDiscoveryWorkspacesClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r StorageDiscoveryWorkspaceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-storage-%[1]d"
  location = "%[2]s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_storage_discovery_workspace" "test" {
  name                = "acctestsdw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  workspace_roots = [data.azurerm_subscription.current.id]

  scope {
    display_name   = "TestScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r StorageDiscoveryWorkspaceResource) requiresImport(data acceptance.TestData) string {
	template := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_storage_discovery_workspace" "import" {
  name                = azurerm_storage_discovery_workspace.test.name
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  workspace_roots = [data.azurerm_subscription.current.id]

  scope {
    display_name   = "TestScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }
}
`, template)
}

func (r StorageDiscoveryWorkspaceResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-storage-%[1]d"
  location = "%[2]s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_storage_discovery_workspace" "test" {
  name                = "acctestsdw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  description         = "Test Storage Discovery Workspace"
  sku                 = "Standard"

  workspace_roots = [data.azurerm_subscription.current.id]

  scope {
    display_name   = "TestScopeOne"
    resource_types = ["Microsoft.Storage/storageAccounts"]
    tag_keys_only  = ["tag1", "tag2"]
    tags = {
      tag3 = "value3"
    }
  }

  scope {
    display_name   = "TestScopeTwo"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }

  tags = {
    environment = "test"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r StorageDiscoveryWorkspaceResource) resourceGroupRoots(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-storage-%[1]d"
  location = "%[2]s"
}

resource "azurerm_resource_group" "alt" {
  name     = "acctestRG-storage-alt-%[1]d"
  location = "%[2]s"
}

resource "azurerm_storage_discovery_workspace" "test" {
  name                = "acctestsdw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  workspace_roots = [
    azurerm_resource_group.test.id,
    azurerm_resource_group.alt.id,
  ]

  scope {
    display_name   = "TestScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r StorageDiscoveryWorkspaceResource) updateComplete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-storage-%[1]d"
  location = "%[2]s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_storage_discovery_workspace" "test" {
  name                = "acctestsdw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  description         = "Updated Storage Discovery Workspace"
  sku                 = "Free"

  workspace_roots = [data.azurerm_subscription.current.id]

  scope {
    display_name   = "TestScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }

  scope {
    display_name   = "AdditionalScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
    tag_keys_only  = ["environment"]
  }

  scope {
    display_name   = "AnotherScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }

  tags = {
    environment = "test"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r StorageDiscoveryWorkspaceResource) updateScopeProperties(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-storage-%[1]d"
  location = "%[2]s"
}

data "azurerm_subscription" "current" {}

resource "azurerm_storage_discovery_workspace" "test" {
  name                = "acctestsdw-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  description         = "Updated Storage Discovery Workspace"
  sku                 = "Free"

  workspace_roots = [data.azurerm_subscription.current.id]

  scope {
    display_name   = "TestScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
    tag_keys_only  = ["environment", "team"]
    tags = {
      tier = "production"
    }
  }

  scope {
    display_name   = "AdditionalScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
    tag_keys_only  = ["environment"]
  }

  scope {
    display_name   = "AnotherScope"
    resource_types = ["Microsoft.Storage/storageAccounts"]
  }

  tags = {
    environment = "test"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
