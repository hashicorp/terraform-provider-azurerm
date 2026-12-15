// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package container_registry_token_password_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01/tokens"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ContainerRegistryTokenPasswordResource struct {
	Expiry time.Time
}

func TestAccContainerRegistryTokenPassword_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccContainerRegistryTokenPassword_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
	})
}

func TestAccContainerRegistryTokenPassword_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value", "password2.0.value"),
	})
}

func TestAccContainerRegistryTokenPassword_update(t *testing.T) {
	t.Skip("Enable this test after removing the `ForceNew` on the `passwordx.expiry`")
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value", "password2.0.value"),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
	})
}

// Regression test for https://github.com/hashicorp/terraform-provider-azurerm/issues/19138
func TestAccContainerRegistryTokenPassword_updateExpiryReflectNewValue(t *testing.T) {
	t.Skip("Enable this test after removing the `ForceNew` on the `passwordx.expiry`")
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{}

	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.expiryReflectValue(data, time.Now().Add(time.Hour).Format(time.RFC3339), "password1"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
		{
			Config: r.expiryReflectValue(data, time.Now().Add(2*time.Hour).Format(time.RFC3339), "password2"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
	})
}

func TestAccContainerRegistryTokenPassword_replace(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.basicWithACRName("acctest1", data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
		{
			Config: r.basicWithACRName("acctest2", data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("password1.0.value"),
	})
}

func TestAccContainerRegistryTokenPassword_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_container_registry_token_password", "test")
	r := ContainerRegistryTokenPasswordResource{Expiry: time.Now().Add(time.Hour)}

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

func (r ContainerRegistryTokenPasswordResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	client := containersclient.From(clients).ContainerRegistryClient.Tokens

	id, err := parse.ContainerRegistryTokenPasswordID(state.ID)
	if err != nil {
		return nil, err
	}

	tokenId := tokens.NewTokenID(id.SubscriptionId, id.ResourceGroup, id.RegistryName, id.TokenName)

	resp, err := client.Get(ctx, tokenId)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	if resp.Model == nil {
		return nil, fmt.Errorf("checking for presence of existing %s: unexpected nil Model", id)
	}
	props := resp.Model.Properties
	if props == nil {
		return nil, fmt.Errorf("checking for presence of existing %s: unexpected nil tokenProperties", id)
	}
	cred := props.Credentials
	if cred == nil {
		return nil, fmt.Errorf("checking for presence of existing %s: unexpected nil tokenProperties.credentials", id)
	}
	pwds := cred.Passwords
	if pwds == nil {
		return nil, fmt.Errorf("checking for presence of existing %s: unexpected nil tokenProperties.credentials.passwords", id)
	}
	// ACR token with no password returns a empty array for ".password"
	return pointer.To(len(*pwds) != 0), nil
}

func (r ContainerRegistryTokenPasswordResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_token_password" "test" {
  container_registry_token_id = azurerm_container_registry_token.test.id
  password1 {}
}
`, template)
}

func (r ContainerRegistryTokenPasswordResource) expiryReflectValue(data acceptance.TestData, expiry, tagName string) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_token_password" "test" {
  container_registry_token_id = azurerm_container_registry_token.test.id
  password1 {
    expiry = %q
  }
}

resource "azurerm_resource_group" "consumer" {
  name     = "acctestRG-acr-consumer-%d"
  location = "%s"
  tags = {
    %s = azurerm_container_registry_token_password.test.password1.0.value
  }
}
`, template, expiry, data.RandomInteger, data.Locations.Primary, tagName)
}

func (r ContainerRegistryTokenPasswordResource) complete(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_token_password" "test" {
  container_registry_token_id = azurerm_container_registry_token.test.id
  password1 {
    expiry = %q
  }
  password2 {
    expiry = %q
  }
}
`, template, r.Expiry.Format(time.RFC3339), r.Expiry.Format(time.RFC3339))
}

func (r ContainerRegistryTokenPasswordResource) requiresImport(data acceptance.TestData) string {
	template := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_token_password" "import" {
  container_registry_token_id = azurerm_container_registry_token.test.id
  password1 {}
}
`, template)
}

func (r ContainerRegistryTokenPasswordResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-acr-%d"
  location = "%s"
}

resource "azurerm_container_registry" "test" {
  name                = "testacccr%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  sku                 = "Premium"
  admin_enabled       = true
}

# use system wide scope map for tests
data "azurerm_container_registry_scope_map" "pull_repos" {
  name                    = "_repositories_pull"
  container_registry_name = azurerm_container_registry.test.name
  resource_group_name     = azurerm_container_registry.test.resource_group_name
}

resource "azurerm_container_registry_token" "test" {
  name                    = "testtoken-%d"
  resource_group_name     = azurerm_resource_group.test.name
  container_registry_name = azurerm_container_registry.test.name
  scope_map_id            = data.azurerm_container_registry_scope_map.pull_repos.id
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r ContainerRegistryTokenPasswordResource) basicWithACRName(name string, data acceptance.TestData) string {
	template := r.templateWithACRName(name, data)
	return fmt.Sprintf(`
%s

resource "azurerm_container_registry_token_password" "test" {
  container_registry_token_id = azurerm_container_registry_token.test.id
  password1 {}
}
`, template)
}

func (r ContainerRegistryTokenPasswordResource) templateWithACRName(name string, data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-acr-%d"
  location = "%s"
}

resource "azurerm_container_registry" "test" {
  name                = "%s%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  sku                 = "Premium"
  admin_enabled       = true
}

# use system wide scope map for tests
data "azurerm_container_registry_scope_map" "pull_repos" {
  name                    = "_repositories_pull"
  container_registry_name = azurerm_container_registry.test.name
  resource_group_name     = azurerm_container_registry.test.resource_group_name
}

resource "azurerm_container_registry_token" "test" {
  name                    = "testtoken-%d"
  resource_group_name     = azurerm_resource_group.test.name
  container_registry_name = azurerm_container_registry.test.name
  scope_map_id            = data.azurerm_container_registry_scope_map.pull_repos.id
}
`, data.RandomInteger, data.Locations.Primary, name, data.RandomInteger, data.RandomInteger)
}
