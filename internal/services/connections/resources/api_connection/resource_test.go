// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_connection_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2016-06-01/connections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	connectionsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/connections/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApiConnectionResource struct{}

func TestAccApiConnection_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccApiConnection_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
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

func TestAccApiConnection_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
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

func TestAccApiConnection_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("parameter_values"),
		{
			// re-add
			Config: r.completeUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("parameter_values"),
	})
}

func TestAccApiConnection_kind(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.kind(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("kind").HasValue("V1"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApiConnection_parameterValueSet(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.parameterValueSet(data, "azurerm_key_vault.test.name"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.parameterValueSet(data, "azurerm_key_vault.test2.name"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApiConnection_parameterValueType(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_connection", "test")
	r := ApiConnectionResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.parameterValueType(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (t ApiConnectionResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := connections.ParseConnectionID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := connectionsclient.From(client).ConnectionsClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}

		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (t ApiConnectionResource) basic(data acceptance.TestData) string {
	template := t.template(data)
	return fmt.Sprintf(`
%[1]s

resource "azurerm_api_connection" "test" {
  name                = "acctestconn-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test.id
}
`, template, data.RandomInteger)
}

func (t ApiConnectionResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_api_connection" "import" {
  name                = azurerm_api_connection.test.name
  resource_group_name = azurerm_api_connection.test.resource_group_name
  managed_api_id      = azurerm_api_connection.test.managed_api_id
}
`, t.basic(data))
}

func (t ApiConnectionResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_api_connection" "test" {
  name                = "acctestconn-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test.id
  display_name        = "Example 1"

  parameter_values = {
    connectionString = azurerm_servicebus_namespace.test.default_primary_connection_string
  }

  tags = {
    Hello = "World"
  }

  lifecycle {
    ignore_changes = ["parameter_values"] # not returned from the API
  }
}

resource "azurerm_api_connection" "test_sftpwithssh" {
  name                = "acctestconn-%[2]d-sftpwithssh"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test_sftpwithssh.id
  display_name        = "test"

  parameter_values = {
    "hostName"                = "foo.bar.com",
    "userName"                = "username",
    "password"                = "password",
    "sshPrivateKey"           = "",
    "sshPrivateKeyPassphrase" = "",
    "portNumber"              = "22",
    "acceptAnySshHostKey"     = "true",
    "sshHostKeyFingerprint"   = "",
    "rootFolder"              = "/root",
  }

  tags = {
    Hello = "World"
  }

  lifecycle {
    ignore_changes = [
      parameter_values["password"],
      parameter_values["sshPrivateKey"],
      parameter_values["sshPrivateKeyPassphrase"]
    ]
  }
}
`, t.template(data), data.RandomInteger)
}

func (t ApiConnectionResource) completeUpdated(data acceptance.TestData) string {
	template := t.template(data)
	return fmt.Sprintf(`
%[1]s

resource "azurerm_api_connection" "test" {
  name                = "acctestconn-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test.id
  display_name        = "Example 2"

  parameter_values = {
    connectionString = azurerm_servicebus_namespace.test.default_primary_connection_string
  }

  tags = {
    Another = "Tag"
    Hello   = "World"
  }

  lifecycle {
    ignore_changes = ["parameter_values"] # not returned from the API
  }
}

resource "azurerm_api_connection" "test_sftpwithssh" {
  name                = "acctestconn-%[2]d-sftpwithssh"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test_sftpwithssh.id
  display_name        = "test"

  parameter_values = {
    "hostName"                = "foo.bar.com",
    "userName"                = "aBetterUsername",
    "password"                = "password",
    "sshPrivateKey"           = "",
    "sshPrivateKeyPassphrase" = "",
    "portNumber"              = "23",
    "acceptAnySshHostKey"     = "true",
    "sshHostKeyFingerprint"   = "",
    "rootFolder"              = "/root",
  }

  tags = {
    Hello = "World"
  }

  lifecycle {
    ignore_changes = [
      parameter_values["password"],
      parameter_values["sshPrivateKey"],
      parameter_values["sshPrivateKeyPassphrase"]
    ]
  }
}
`, template, data.RandomInteger)
}

func (ApiConnectionResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-conn-%[1]d"
  location = %[2]q
}

resource "azurerm_logic_app_workflow" "test" {
  name                = "acctestlaw-conn-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_servicebus_namespace" "test" {
  name                = "acctestsbn-conn-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Basic"
}

data "azurerm_managed_api" "test" {
  name     = "servicebus"
  location = azurerm_resource_group.test.location
}

data "azurerm_managed_api" "test_sftpwithssh" {
  name     = "sftpwithssh"
  location = azurerm_resource_group.test.location
}
`, data.RandomInteger, data.Locations.Primary)
}

func (t ApiConnectionResource) kind(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_api_connection" "test" {
  name                = "acctestconn-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test.id
  kind                = "V1"
}
`, t.template(data), data.RandomInteger)
}

func (t ApiConnectionResource) parameterValueSet(data acceptance.TestData, vaultName string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-conn-%[1]d"
  location = %[2]q
}

resource "azurerm_key_vault" "test" {
  name                = "acctestkv1%[3]s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_key_vault" "test2" {
  name                = "acctestkv2%[3]s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

data "azurerm_managed_api" "test" {
  name     = "keyvault"
  location = azurerm_resource_group.test.location
}

resource "azurerm_api_connection" "test" {
  name                = "acctestconn-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  managed_api_id      = data.azurerm_managed_api.test.id

  parameter_value_set {
    name = "oauthMI"
    values = {
      vaultName = %[4]s
    }
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, vaultName)
}

func (t ApiConnectionResource) parameterValueType(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-conn-%[1]d"
  location = %[2]q
}

data "azurerm_managed_api" "test" {
  name     = "azureblob"
  location = azurerm_resource_group.test.location
}

resource "azurerm_api_connection" "test" {
  name                 = "acctestconn-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  managed_api_id       = data.azurerm_managed_api.test.id
  parameter_value_type = "Alternative"
}
`, data.RandomInteger, data.Locations.Primary)
}
