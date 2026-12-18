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

resource "azurerm_cognitive_account_capability_host_agents" "example" {
  cognitive_account_id = azurerm_cognitive_account.example.id
}
