# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "azurerm" {
  features {}
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "example" {
  name     = "${var.prefix}-resources"
  location = var.location
}

resource "azurerm_log_analytics_workspace" "example" {
  name                = "${var.prefix}-law"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_user_assigned_identity" "example" {
  name                = "${var.prefix}-identity"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
}

resource "azurerm_key_vault" "example" {
  name                       = "${var.prefix}kv"
  location                   = azurerm_resource_group.example.location
  resource_group_name        = azurerm_resource_group.example.name
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  purge_protection_enabled   = true
  rbac_authorization_enabled = false

  # Allow the Firewall Policy's managed identity to read the certificate
  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = azurerm_user_assigned_identity.example.principal_id

    secret_permissions      = ["Get", "List"]
    certificate_permissions = ["Get", "List"]
  }

  # Allow the deploying principal to create the certificate below
  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = data.azurerm_client_config.current.object_id

    secret_permissions      = ["Get", "List", "Set", "Delete", "Purge"]
    certificate_permissions = ["Get", "List", "Create", "Delete", "Purge", "Import"]
  }
}

resource "azurerm_key_vault_certificate" "example" {
  name         = "${var.prefix}-cert"
  key_vault_id = azurerm_key_vault.example.id

  certificate_policy {
    issuer_parameters {
      name = "Self"
    }

    key_properties {
      exportable = true
      key_size   = 2048
      key_type   = "RSA"
      reuse_key  = true
    }

    lifetime_action {
      action {
        action_type = "AutoRenew"
      }

      trigger {
        days_before_expiry = 30
      }
    }

    secret_properties {
      content_type = "application/x-pkcs12"
    }

    x509_certificate_properties {
      key_usage = [
        "cRLSign",
        "dataEncipherment",
        "digitalSignature",
        "keyAgreement",
        "keyCertSign",
        "keyEncipherment",
      ]

      subject            = "CN=${var.prefix}.example.com"
      validity_in_months = 12
    }
  }
}

# Storage used to host the PAC file referenced by the explicit_proxy block below
resource "azurerm_storage_account" "example" {
  name                     = "${var.prefix}pacsa"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "example" {
  name                  = "pacfiles"
  storage_account_id    = azurerm_storage_account.example.id
  container_access_type = "blob"
}

resource "azurerm_storage_blob" "example" {
  name                 = "proxy.pac"
  storage_container_id = azurerm_storage_container.example.id
  type                 = "Block"
  source_content       = "function FindProxyForURL(url, host) { return \"DIRECT\"; }"
}

resource "azurerm_firewall_policy" "example" {
  name                     = "${var.prefix}-policy"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  sku                      = "Premium"
  threat_intelligence_mode = "Alert"

  private_ip_ranges                 = ["10.0.0.0/8", "192.168.0.0/16"]
  auto_learn_private_ranges_enabled = true
  sql_redirect_allowed              = true

  dns {
    proxy_enabled = true
    servers       = ["8.8.8.8", "8.8.4.4"]
  }

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.example.id]
  }

  insights {
    enabled                            = true
    default_log_analytics_workspace_id = azurerm_log_analytics_workspace.example.id
    retention_in_days                  = 30

    log_analytics_workspace {
      id                = azurerm_log_analytics_workspace.example.id
      firewall_location = azurerm_resource_group.example.location
    }
  }

  intrusion_detection {
    mode = "Alert"

    signature_overrides {
      id    = "2525130"
      state = "Deny"
    }

    traffic_bypass {
      name                  = "AllowInternalTraffic"
      protocol              = "TCP"
      description           = "Bypass intrusion detection for internal subnet traffic"
      destination_addresses = ["10.0.1.0/24"]
      destination_ports     = ["443"]
      source_addresses      = ["10.0.0.0/24"]
    }

    private_ranges = ["10.0.0.0/8", "192.168.0.0/16"]
  }

  threat_intelligence_allowlist {
    fqdns        = ["*.example.com"]
    ip_addresses = ["10.0.0.0/24"]
  }

  tls_certificate {
    key_vault_secret_id = azurerm_key_vault_certificate.example.secret_id
    name                = azurerm_key_vault_certificate.example.name
  }

  explicit_proxy {
    enabled         = true
    http_port       = 8080
    https_port      = 8443
    enable_pac_file = true
    pac_file_port   = 8080
    pac_file        = azurerm_storage_blob.example.url
  }

  tags = {
    environment = "example"
  }
}
