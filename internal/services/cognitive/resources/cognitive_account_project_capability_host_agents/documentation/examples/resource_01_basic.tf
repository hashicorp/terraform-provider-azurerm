resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_cognitive_account" "example" {
  name                       = "example-cognitive-account"
  location                   = azurerm_resource_group.example.location
  resource_group_name        = azurerm_resource_group.example.name
  kind                       = "AIServices"
  sku_name                   = "S0"
  project_management_enabled = true
  custom_subdomain_name      = "example-cognitive-account"

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_cognitive_account_project" "example" {
  name                 = "example-project"
  cognitive_account_id = azurerm_cognitive_account.example.id
  location             = azurerm_resource_group.example.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_storage_account" "example" {
  name                     = "examplestorageacct"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_cosmosdb_account" "example" {
  name                         = "examplecosmosdbacct"
  location                     = azurerm_resource_group.example.location
  resource_group_name          = azurerm_resource_group.example.name
  offer_type                   = "Standard"
  kind                         = "GlobalDocumentDB"
  local_authentication_enabled = false

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = azurerm_resource_group.example.location
    failover_priority = 0
  }
}

resource "azurerm_search_service" "example" {
  name                         = "example-search-service"
  resource_group_name          = azurerm_resource_group.example.name
  location                     = azurerm_resource_group.example.location
  sku                          = "standard"
  local_authentication_enabled = true
  authentication_failure_mode  = "http403"
}

resource "azurerm_role_assignment" "storage" {
  scope                = azurerm_storage_account.example.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_cognitive_account_project.example.identity[0].principal_id
}

resource "azurerm_role_assignment" "storage_account" {
  scope                = azurerm_storage_account.example.id
  role_definition_name = "Storage Account Contributor"
  principal_id         = azurerm_cognitive_account_project.example.identity[0].principal_id
}

resource "azurerm_role_assignment" "cosmosdb" {
  scope                = azurerm_cosmosdb_account.example.id
  role_definition_name = "Cosmos DB Operator"
  principal_id         = azurerm_cognitive_account_project.example.identity[0].principal_id
}

resource "azurerm_role_assignment" "search_index" {
  scope                = azurerm_search_service.example.id
  role_definition_name = "Search Index Data Contributor"
  principal_id         = azurerm_cognitive_account_project.example.identity[0].principal_id
}

resource "azurerm_role_assignment" "search_service" {
  scope                = azurerm_search_service.example.id
  role_definition_name = "Search Service Contributor"
  principal_id         = azurerm_cognitive_account_project.example.identity[0].principal_id
}

resource "azurerm_cognitive_account_project_connection_entra_id" "storage" {
  name                         = "example-storage"
  cognitive_account_project_id = azurerm_cognitive_account_project.example.id
  category                     = "AzureStorageAccount"
  target                       = azurerm_storage_account.example.primary_blob_endpoint

  metadata = {
    ResourceId = azurerm_storage_account.example.id
  }
}

resource "azurerm_cognitive_account_project_connection_entra_id" "cosmosdb" {
  name                         = "example-cosmosdb"
  cognitive_account_project_id = azurerm_cognitive_account_project.example.id
  category                     = "CosmosDb"
  target                       = azurerm_cosmosdb_account.example.endpoint

  metadata = {
    ResourceId = azurerm_cosmosdb_account.example.id
  }
}

resource "azurerm_cognitive_account_project_connection_entra_id" "search" {
  name                         = "example-search"
  cognitive_account_project_id = azurerm_cognitive_account_project.example.id
  category                     = "CognitiveSearch"
  target                       = "https://${azurerm_search_service.example.name}.search.windows.net/"

  metadata = {
    ResourceId = azurerm_search_service.example.id
  }
}

resource "azurerm_cognitive_account_capability_host_agents" "example" {
  cognitive_account_id = azurerm_cognitive_account.example.id
}

resource "azurerm_cognitive_account_project_capability_host_agents" "example" {
  cognitive_account_project_id                = azurerm_cognitive_account_project.example.id
  cognitive_account_capability_host_agents_id = azurerm_cognitive_account_capability_host_agents.example.id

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
