// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CognitiveAccountProjectCapabilityHostAgentsResource struct{}

func TestAccCognitiveAccountProjectCapabilityHostAgents_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_project_capability_host_agents", "test")
	r := CognitiveAccountProjectCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountProjectCapabilityHostAgents_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_project_capability_host_agents", "test")
	r := CognitiveAccountProjectCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountProjectCapabilityHostAgents_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_project_capability_host_agents", "test")
	r := CognitiveAccountProjectCapabilityHostAgentsResource{}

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

func TestAccCognitiveAccountProjectCapabilityHostAgents_connectionFromOtherProject(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cognitive_account_project_capability_host_agents", "test")
	r := CognitiveAccountProjectCapabilityHostAgentsResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.connectionFromOtherProject(data),
			ExpectError: regexp.MustCompile("does not belong to the Cognitive Account Project"),
		},
	})
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := commonids.ParseCompositeResourceID(state.ID, &projectcapabilityhost.ProjectCapabilityHostId{}, &accountcapabilityhost.CapabilityHostId{})
	if err != nil {
		return nil, err
	}

	resp, err := cognitiveclient.From(clients).ProjectCapabilityHostClient.Get(ctx, *id.First)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) connectionFromOtherProject(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cognitive_account_project" "other" {
  name                 = "acctest-proj-other-%[2]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  location             = azurerm_resource_group.test.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_cognitive_account_project_connection_entra_id" "other" {
  name                         = "acctest-other-%[2]d"
  cognitive_account_project_id = azurerm_cognitive_account_project.other.id
  category                     = "AzureStorageAccount"
  target                       = azurerm_storage_account.test.primary_blob_endpoint

  metadata = {
    ResourceId = azurerm_storage_account.test.id
  }
}

resource "azurerm_cognitive_account_project_capability_host_agents" "test" {
  cognitive_account_project_id                = azurerm_cognitive_account_project.test.id
  cognitive_account_capability_host_agents_id = azurerm_cognitive_account_capability_host_agents.test.id
  storage_connection_id                       = azurerm_cognitive_account_project_connection_entra_id.other.id
  thread_storage_connection_id                = azurerm_cognitive_account_project_connection_entra_id.other.id
  vector_store_connection_id                  = azurerm_cognitive_account_project_connection_entra_id.other.id
}
`, r.template(data), data.RandomInteger)
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cognitive_account_project_capability_host_agents" "test" {
  cognitive_account_project_id                = azurerm_cognitive_account_project.test.id
  cognitive_account_capability_host_agents_id = azurerm_cognitive_account_capability_host_agents.test.id
  storage_connection_id                       = azurerm_cognitive_account_project_connection_entra_id.storage.id
  thread_storage_connection_id                = azurerm_cognitive_account_project_connection_entra_id.cosmosdb.id
  vector_store_connection_id                  = azurerm_cognitive_account_project_connection_entra_id.search.id

  depends_on = [
    azurerm_role_assignment.cosmosdb,
    azurerm_role_assignment.search_index,
    azurerm_role_assignment.search_service,
    azurerm_role_assignment.storage,
    azurerm_role_assignment.storage_account,
  ]
}
`, r.template(data))
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cognitive_account_project_capability_host_agents" "import" {
  cognitive_account_project_id                = azurerm_cognitive_account_project_capability_host_agents.test.cognitive_account_project_id
  cognitive_account_capability_host_agents_id = azurerm_cognitive_account_project_capability_host_agents.test.cognitive_account_capability_host_agents_id
  storage_connection_id                       = azurerm_cognitive_account_project_capability_host_agents.test.storage_connection_id
  thread_storage_connection_id                = azurerm_cognitive_account_project_capability_host_agents.test.thread_storage_connection_id
  vector_store_connection_id                  = azurerm_cognitive_account_project_capability_host_agents.test.vector_store_connection_id
}
`, r.basic(data))
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cognitive_account" "openai" {
  name                = "acctest-cogacc-openai-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  kind                = "OpenAI"
  sku_name            = "S0"
}

resource "azurerm_cognitive_account_project_connection_entra_id" "openai" {
  name                         = "acctest-openai-%[2]d"
  cognitive_account_project_id = azurerm_cognitive_account_project.test.id
  category                     = "AzureOpenAI"
  target                       = azurerm_cognitive_account.openai.endpoint

  metadata = {
    ApiType    = "Azure"
    ResourceId = azurerm_cognitive_account.openai.id
  }
}

resource "azurerm_cognitive_account_project_capability_host_agents" "test" {
  cognitive_account_project_id                = azurerm_cognitive_account_project.test.id
  cognitive_account_capability_host_agents_id = azurerm_cognitive_account_capability_host_agents.test.id
  ai_services_connection_id                   = azurerm_cognitive_account_project_connection_entra_id.openai.id
  storage_connection_id                       = azurerm_cognitive_account_project_connection_entra_id.storage.id
  thread_storage_connection_id                = azurerm_cognitive_account_project_connection_entra_id.cosmosdb.id
  vector_store_connection_id                  = azurerm_cognitive_account_project_connection_entra_id.search.id

  depends_on = [
    azurerm_role_assignment.cosmosdb,
    azurerm_role_assignment.search_index,
    azurerm_role_assignment.search_service,
    azurerm_role_assignment.storage,
    azurerm_role_assignment.storage_account,
  ]
}
`, r.template(data), data.RandomInteger)
}

func (r CognitiveAccountProjectCapabilityHostAgentsResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cognitive-pch-%[1]d"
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

resource "azurerm_cognitive_account_project" "test" {
  name                 = "acctest-proj-%[1]d"
  cognitive_account_id = azurerm_cognitive_account.test.id
  location             = azurerm_resource_group.test.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_cognitive_account_capability_host_agents" "test" {
  cognitive_account_id = azurerm_cognitive_account.test.id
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
  name                         = "acctestsearch%[1]d"
  resource_group_name          = azurerm_resource_group.test.name
  location                     = azurerm_resource_group.test.location
  sku                          = "standard"
  local_authentication_enabled = true
  authentication_failure_mode  = "http403"
}

resource "azurerm_role_assignment" "storage" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_cognitive_account_project.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "storage_account" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Account Contributor"
  principal_id         = azurerm_cognitive_account_project.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "cosmosdb" {
  scope                = azurerm_cosmosdb_account.test.id
  role_definition_name = "Cosmos DB Operator"
  principal_id         = azurerm_cognitive_account_project.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "search_index" {
  scope                = azurerm_search_service.test.id
  role_definition_name = "Search Index Data Contributor"
  principal_id         = azurerm_cognitive_account_project.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "search_service" {
  scope                = azurerm_search_service.test.id
  role_definition_name = "Search Service Contributor"
  principal_id         = azurerm_cognitive_account_project.test.identity[0].principal_id
}

resource "azurerm_cognitive_account_project_connection_entra_id" "storage" {
  name                         = "acctest-strg-%[1]d"
  cognitive_account_project_id = azurerm_cognitive_account_project.test.id
  category                     = "AzureStorageAccount"
  target                       = azurerm_storage_account.test.primary_blob_endpoint

  metadata = {
    ResourceId = azurerm_storage_account.test.id
  }
}

resource "azurerm_cognitive_account_project_connection_entra_id" "cosmosdb" {
  name                         = "acctest-cosmos-%[1]d"
  cognitive_account_project_id = azurerm_cognitive_account_project.test.id
  category                     = "CosmosDb"
  target                       = azurerm_cosmosdb_account.test.endpoint

  metadata = {
    ResourceId = azurerm_cosmosdb_account.test.id
  }
}

resource "azurerm_cognitive_account_project_connection_entra_id" "search" {
  name                         = "acctest-search-%[1]d"
  cognitive_account_project_id = azurerm_cognitive_account_project.test.id
  category                     = "CognitiveSearch"
  target                       = "https://${azurerm_search_service.test.name}.search.windows.net/"

  metadata = {
    ResourceId = azurerm_search_service.test.id
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
