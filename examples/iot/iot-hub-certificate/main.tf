# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "example" {
  name     = "example-iot-hub-certificate-rg"
  location = var.location
}

resource "azurerm_iothub_dps_certificate" "example" {
  name                = "example-dps-certificate"
  resource_group_name = azurerm_resource_group.example.name
  iot_dps_name        = var.iot_hub_dps_name
  certificate_content = filebase64(var.dps_cert_content)
  is_verified         = false
}
