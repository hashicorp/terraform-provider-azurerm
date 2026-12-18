// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CognitiveAccountCapabilityHostAgentsResource struct{}

func TestAccCognitiveAccountCapabilityHostAgents_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_capability_host_agents", "test")
	r := CognitiveAccountCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountCapabilityHostAgents_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_capability_host_agents", "test")
	r := CognitiveAccountCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountCapabilityHostAgents_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_capability_host_agents", "test")
	r := CognitiveAccountCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountCapabilityHostAgents_connectionFromOtherAccount(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_capability_host_agents", "test")
	r := CognitiveAccountCapabilityHostAgentsResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.connectionFromOtherAccount(data),
			ExpectError: regexp.MustCompile("does not belong to the Cognitive Account"),
		},
	})
}

func (r CognitiveAccountCapabilityHostAgentsResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := accountcapabilityhost.ParseCapabilityHostID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := cognitiveclient.From(clients).AccountCapabilityHostClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r CognitiveAccountCapabilityHostAgentsResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cognitive_account_capability_host_agents" "test" {
  cognitive_account_id = azurerm_cognitive_account.test.id
}
`, r.template(data), data.RandomInteger)
}

func (r CognitiveAccountCapabilityHostAgentsResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cognitive_account_capability_host_agents" "import" {
  cognitive_account_id = azurerm_cognitive_account_capability_host_agents.test.cognitive_account_id
}
`, r.basic(data))
}

func (r CognitiveAccountCapabilityHostAgentsResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_virtual_network" "test" {
  name                = "acctestvnet-%[2]d"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                 = "acctestsubnet-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.1.0/24"]

  delegation {
    name = "Microsoft.App/environments"

    service_delegation {
      name = "Microsoft.App/environments"
      actions = [
        "Microsoft.Network/virtualNetworks/subnets/join/action",
      ]
    }
  }
}

resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%[3]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_cosmosdb_account" "test" {
  name                         = "acctestcdb%[3]s"
  location                     = azurerm_resource_group.test.location
  resource_group_name          = azurerm_resource_group.test.name
  offer_type                   = "Standard"
  kind                         = "GlobalDocumentDB"
  local_authentication_enabled = false

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = azurerm_resource_group.test.location
    failover_priority = 0
  }
}

resource "azurerm_search_service" "test" {
  name                = "acctestsearch%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  sku                 = "standard"
}

resource "azurerm_cognitive_account" "openai" {
  name                = "acctest-cogacc-openai-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  kind                = "OpenAI"
  sku_name            = "S0"
}

resource "azurerm_cognitive_account_connection_entra_id" "storage" {
  name                 = "acctest-storage-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  category             = "AzureStorageAccount"
  target               = azurerm_storage_account.test.primary_blob_endpoint

  metadata = {
    ResourceId = azurerm_storage_account.test.id
  }
}

resource "azurerm_cognitive_account_connection_entra_id" "cosmosdb" {
  name                 = "acctest-cosmosdb-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  category             = "CosmosDb"
  target               = azurerm_cosmosdb_account.test.endpoint

  metadata = {
    ResourceId = azurerm_cosmosdb_account.test.id
  }
}

resource "azurerm_cognitive_account_connection_entra_id" "search" {
  name                 = "acctest-search-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  category             = "CognitiveSearch"
  target               = "https://${azurerm_search_service.test.name}.search.windows.net/"

  metadata = {
    ResourceId = azurerm_search_service.test.id
  }
}

resource "azurerm_cognitive_account_connection_entra_id" "openai" {
  name                 = "acctest-openai-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  category             = "AzureOpenAI"
  target               = azurerm_cognitive_account.openai.endpoint

  metadata = {
    ApiType    = "Azure"
    ResourceId = azurerm_cognitive_account.openai.id
  }
}

resource "azurerm_cognitive_account_capability_host_agents" "test" {
  cognitive_account_id = azurerm_cognitive_account.test.id

  description = "Acceptance Test Capability Host"
  subnet_id   = azurerm_subnet.test.id

  ai_services_connection_id    = azurerm_cognitive_account_connection_entra_id.openai.id
  storage_connection_id        = azurerm_cognitive_account_connection_entra_id.storage.id
  thread_storage_connection_id = azurerm_cognitive_account_connection_entra_id.cosmosdb.id
  vector_store_connection_id   = azurerm_cognitive_account_connection_entra_id.search.id
}
`, r.template(data), data.RandomInteger, data.RandomString)
}

func (r CognitiveAccountCapabilityHostAgentsResource) connectionFromOtherAccount(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cognitive_account" "other" {
  name                = "acctest-cogacc-other-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  kind                = "OpenAI"
  sku_name            = "S0"
}

resource "azurerm_cognitive_account_connection_entra_id" "other" {
  name                 = "acctest-other-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.other.id
  category             = "AzureOpenAI"
  target               = azurerm_cognitive_account.other.endpoint

  metadata = {
    ApiType    = "Azure"
    ResourceId = azurerm_cognitive_account.other.id
  }
}

resource "azurerm_cognitive_account_capability_host_agents" "test" {
  cognitive_account_id         = azurerm_cognitive_account.test.id
  storage_connection_id        = azurerm_cognitive_account_connection_entra_id.other.id
  thread_storage_connection_id = azurerm_cognitive_account_connection_entra_id.other.id
  vector_store_connection_id   = azurerm_cognitive_account_connection_entra_id.other.id
}
`, r.template(data), data.RandomInteger)
}

func (r CognitiveAccountCapabilityHostAgentsResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cognitive-ch-%[1]d"
  location = "%[2]s"
}

resource "azurerm_cognitive_account" "test" {
  name                       = "acctest-cogacc-%[1]d"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  kind                       = "AIServices"
  sku_name                   = "S0"
  project_management_enabled = true
  custom_subdomain_name      = "acctestaiservices-%[1]d"

  identity {
    type = "SystemAssigned"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
