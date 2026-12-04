# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "example" {
  name     = "${var.prefix}-resources"
  location = var.location
}

resource "azurerm_storage_account" "example" {
  name                     = "${var.prefix}sa"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_account" "discovered" {
  name                     = "${var.prefix}ds"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_monitor_health_model" "example" {
  name                = "${var.prefix}-health-model"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "example" {
  scope                = azurerm_resource_group.example.id
  role_definition_name = "Reader"
  principal_id         = azurerm_monitor_health_model.example.identity[0].principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_monitor_health_model_authentication_setting" "example" {
  name             = "${var.prefix}-authentication-setting"
  health_model_id  = azurerm_monitor_health_model.example.id
  display_name     = "System Assigned Identity"
  managed_identity = "SystemAssigned"

  depends_on = [azurerm_role_assignment.example]
}

# Add a action group (for example, email_receiver) to send alert notifications.
resource "azurerm_monitor_action_group" "example" {
  name                = "${var.prefix}-action-group"
  resource_group_name = azurerm_resource_group.example.name
  short_name          = "exhmalert"
}

resource "azurerm_monitor_health_model_entity" "root" {
  name                        = azurerm_monitor_health_model.example.root_entity_name
  health_model_id             = azurerm_monitor_health_model.example.id
  display_name                = "Example Workload"
  health_objective_percentage = 99.9

  canvas_position {
    x = 120
    y = 120
  }

  signal_group {
    dependency {
      aggregation_type = "WorstOf"
    }
  }

  alert {
    unhealthy {
      severity         = "Sev2"
      description      = "Example Workload health model root is unhealthy."
      action_group_ids = [azurerm_monitor_action_group.example.id]
    }
  }
}

resource "azurerm_monitor_health_model_entity" "storage" {
  name                        = "${var.prefix}-storage-account"
  health_model_id             = azurerm_monitor_health_model.example.id
  display_name                = "Storage Account"
  health_objective_percentage = 99.9

  canvas_position {
    x = 120
    y = 480
  }

  signal_group {
    azure_resource {
      authentication_setting_name = azurerm_monitor_health_model_authentication_setting.example.name
      target_resource_id          = azurerm_storage_account.example.id
      resource_health_enabled     = true

      signal {
        name                   = "availability"
        signal_definition_name = azurerm_monitor_health_model_signal_definition.storage_availability.name
      }
    }
  }
}

# Use azurerm_monitor_health_model.example.root_entity_name directly if you do not manage the root Entity.
resource "azurerm_monitor_health_model_relationship" "storage" {
  name               = "${var.prefix}-workload-to-storage"
  health_model_id    = azurerm_monitor_health_model.example.id
  parent_entity_name = azurerm_monitor_health_model_entity.root.name
  child_entity_name  = azurerm_monitor_health_model_entity.storage.name
  display_name       = "Workload depends on Storage Account"
}

resource "azurerm_monitor_health_model_signal_definition" "storage_availability" {
  name             = "${var.prefix}-storage-availability"
  health_model_id  = azurerm_monitor_health_model.example.id
  display_name     = "Storage Account Availability"
  refresh_interval = "PT1M"
  data_unit        = "Percent"

  azure_resource_metric {
    metric_namespace = "Microsoft.Storage/storageAccounts"
    metric_name      = "Availability"
    aggregation_type = "Average"
    time_grain       = "PT1M"
  }

  evaluation_rule {
    degraded {
      operator  = "LessThan"
      threshold = 99.9
    }

    unhealthy {
      operator  = "LessThan"
      threshold = 99
    }
  }
}

resource "azurerm_monitor_health_model_discovery_rule" "example" {
  name                        = "${var.prefix}-discover-resources"
  health_model_id             = azurerm_monitor_health_model.example.id
  display_name                = "Discover workload resources"
  authentication_setting_name = azurerm_monitor_health_model_authentication_setting.example.name

  resource_graph_query = "resources | where id =~ '${azurerm_storage_account.discovered.id}' | project id"

  relationship_discovery_enabled = true
  recommended_signals_enabled    = true
  resource_health_signal_enabled = true
}
