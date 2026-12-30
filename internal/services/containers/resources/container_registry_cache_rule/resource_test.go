// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package container_registry_cache_rule_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2023-07-01/cacherules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ContainerRegistryCacheRuleResource struct{}

func TestAccContainerRegistryCacheRule_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_cache_rule", "test")
	r := ContainerRegistryCacheRuleResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccContainerRegistryCacheRule_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_cache_rule", "test")
	r := ContainerRegistryCacheRuleResource{}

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

func TestAccContainerRegistryCacheRule_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_cache_rule", "test")
	r := ContainerRegistryCacheRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_container_registry_cache_rule"),
		},
	})
}

func (t ContainerRegistryCacheRuleResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := cacherules.ParseCacheRuleID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := containersclient.From(clients).CacheRulesClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (ContainerRegistryCacheRuleResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "accTestRG-acr-cache-rule-%d"
  location = "%s"
}

resource "azurerm_container_registry" "test" {
  name                = "testacccr%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Basic"
}

resource "azurerm_container_registry_cache_rule" "test" {
  name                  = "testacc-cr-cache-rule-%d"
  container_registry_id = azurerm_container_registry.test.id
  target_repo           = "target"
  source_repo           = "mcr.microsoft.com/psresource/az"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r ContainerRegistryCacheRuleResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_cache_rule" "import" {
  name                  = azurerm_container_registry_cache_rule.test.name
  container_registry_id = azurerm_container_registry_cache_rule.test.container_registry_id
  target_repo           = azurerm_container_registry_cache_rule.test.target_repo
  source_repo           = azurerm_container_registry_cache_rule.test.source_repo
}
`, r.basic(data))
}
