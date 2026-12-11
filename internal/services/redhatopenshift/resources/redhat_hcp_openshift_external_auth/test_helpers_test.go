// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth_test

import (
	"fmt"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
)

type RedhatHcpOpenshiftNodePoolResource struct{}

type RedhatHcpOpenshiftClusterResource struct{}

func (r RedhatHcpOpenshiftNodePoolResource) removeFromState(dependencies string) string {
	return fmt.Sprintf(`
%s

terraform {
  required_version = ">= 1.7.0"
}

removed {
  from = azurerm_redhat_hcp_openshift_node_pool.test

  lifecycle {
    destroy = false
  }
}
`, dependencies)
}

func (RedhatHcpOpenshiftClusterResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      recover_soft_deleted_key_vaults    = false
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

data "azurerm_client_config" "current" {}

locals {
  control_plane_operator_names = {
    "cluster-api-azure"        = "cp-cluster-api-azure"
    "control-plane"            = "cp-control-plane"
    "cloud-controller-manager" = "cp-cloud-controller-manager"
    "ingress"                  = "cp-ingress"
    "disk-csi-driver"          = "cp-disk-csi-driver"
    "file-csi-driver"          = "cp-file-csi-driver"
    "image-registry"           = "cp-image-registry"
    "cloud-network-config"     = "cp-cloud-network-config"
    "kms"                      = "cp-kms"
  }

  data_plane_operator_names = {
    "disk-csi-driver" = "dp-disk-csi-driver"
    "file-csi-driver" = "dp-file-csi-driver"
    "image-registry"  = "dp-image-registry"
  }

  role_definition_ids = {
    reader                   = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/acdd72a7-3385-48ef-bd42-f606fba81ae7"
    cluster_api_provider     = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/88366f10-ed47-4cc0-9fab-c8a06148393e"
    control_plane_operator   = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/fc0c873f-45e9-4d0d-a7d1-585aab30c6ed"
    cloud_controller_manager = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/a1f96423-95ce-4224-ab27-4e3dc72facd4"
    ingress_operator         = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/0336e1d3-7a87-462b-b6db-342b63f7802c"
    image_registry_operator  = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/8b32b316-c2f5-4ddf-b05b-83dacd2d08b5"
    file_storage_operator    = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/0d7aedc0-15fd-4a67-a412-efad370c947e"
    network_operator         = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/be7a6435-15ae-4171-8f30-4a343eff9e8f"
    key_vault_crypto_user    = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/12338af0-0e69-4776-bea7-57ae8d297424"
    federated_credential     = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/ef318e2a-8334-4a05-9e4a-295a196c6a6e"
    service_managed_identity = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/providers/Microsoft.Authorization/roleDefinitions/c0ff367d-66d8-445e-917c-583feb0ef0d4"
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aro-hcp-%[2]d"
  location = "%[1]s"

  lifecycle {
    ignore_changes = [tags]
  }
}

resource "azurerm_network_security_group" "test" {
  name                = "test-nsg-%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvirtnet%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  address_space       = ["10.0.0.0/16"]
}

resource "azurerm_subnet" "worker_subnet" {
  name                 = "worker-subnet-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/24"]
}

resource "azurerm_subnet_network_security_group_association" "worker" {
  subnet_id                 = azurerm_subnet.worker_subnet.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_subnet" "vnet_integration_subnet" {
  name                 = "vnet-integration-subnet-%[2]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.1.0/24"]

  delegation {
    name = "aro-hcp-delegation"

    service_delegation {
      name = "Microsoft.RedHatOpenShift/hcpOpenShiftClusters"
      actions = [
        "Microsoft.Network/virtualNetworks/subnets/join/action",
      ]
    }
  }
}

resource "azurerm_subnet_network_security_group_association" "vnet_integration" {
  subnet_id                 = azurerm_subnet.vnet_integration_subnet.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_key_vault" "test" {
  name                          = "acctestkv-%[3]s"
  location                      = azurerm_resource_group.test.location
  resource_group_name           = azurerm_resource_group.test.name
  tenant_id                     = data.azurerm_client_config.current.tenant_id
  sku_name                      = "standard"
  rbac_authorization_enabled    = true
  public_network_access_enabled = true
}

resource "azurerm_role_assignment" "key_vault_crypto_officer" {
  scope                = azurerm_key_vault.test.id
  role_definition_name = "Key Vault Crypto Officer"
  principal_id         = data.azurerm_client_config.current.object_id
}

resource "azurerm_key_vault_key" "etcd_encryption_key" {
  name         = "etcd-data-kms-encryption-key"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048
  key_opts     = ["decrypt", "encrypt", "sign", "unwrapKey", "verify", "wrapKey"]

  depends_on = [azurerm_role_assignment.key_vault_crypto_officer]
}

resource "azurerm_user_assigned_identity" "control_plane_operator" {
  count = length(local.control_plane_operator_names)

  name                = "acctest-aro-hcp-%[2]d-${values(local.control_plane_operator_names)[count.index]}"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "data_plane_operator" {
  count = length(local.data_plane_operator_names)

  name                = "acctest-aro-hcp-%[2]d-${values(local.data_plane_operator_names)[count.index]}"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "service" {
  name                = "acctest-aro-hcp-%[2]d-service-managed-identity"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

locals {
  control_plane_operators = {
    for index, name in keys(local.control_plane_operator_names) :
    name => azurerm_user_assigned_identity.control_plane_operator[index]
  }
  data_plane_operators = {
    for index, name in keys(local.data_plane_operator_names) :
    name => azurerm_user_assigned_identity.data_plane_operator[index]
  }

  role_assignments = merge(
    {
      for name, identity in local.control_plane_operators :
      "reader-${name}" => {
        scope              = identity.id
        principal_id       = azurerm_user_assigned_identity.service.principal_id
        role_definition_id = local.role_definition_ids.reader
      }
    },
    {
      for name, identity in local.data_plane_operators :
      "federated-credential-${name}" => {
        scope              = identity.id
        principal_id       = azurerm_user_assigned_identity.service.principal_id
        role_definition_id = local.role_definition_ids.federated_credential
      }
    },
    {
      cluster-api-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.control_plane_operators["cluster-api-azure"].principal_id
        role_definition_id = local.role_definition_ids.cluster_api_provider
      }
      cluster-api-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["cluster-api-azure"].principal_id
        role_definition_id = local.role_definition_ids.cluster_api_provider
      }
      control-plane-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["control-plane"].principal_id
        role_definition_id = local.role_definition_ids.control_plane_operator
      }
      control-plane-nsg = {
        scope              = azurerm_network_security_group.test.id
        principal_id       = local.control_plane_operators["control-plane"].principal_id
        role_definition_id = local.role_definition_ids.control_plane_operator
      }
      cloud-controller-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.control_plane_operators["cloud-controller-manager"].principal_id
        role_definition_id = local.role_definition_ids.cloud_controller_manager
      }
      cloud-controller-nsg = {
        scope              = azurerm_network_security_group.test.id
        principal_id       = local.control_plane_operators["cloud-controller-manager"].principal_id
        role_definition_id = local.role_definition_ids.cloud_controller_manager
      }
      cloud-controller-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["cloud-controller-manager"].principal_id
        role_definition_id = local.role_definition_ids.cloud_controller_manager
      }
      ingress-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.control_plane_operators["ingress"].principal_id
        role_definition_id = local.role_definition_ids.ingress_operator
      }
      ingress-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["ingress"].principal_id
        role_definition_id = local.role_definition_ids.ingress_operator
      }
      file-csi-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.control_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      file-csi-nsg = {
        scope              = azurerm_network_security_group.test.id
        principal_id       = local.control_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      file-csi-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      image-registry-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["image-registry"].principal_id
        role_definition_id = local.role_definition_ids.image_registry_operator
      }
      network-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.control_plane_operators["cloud-network-config"].principal_id
        role_definition_id = local.role_definition_ids.network_operator
      }
      network-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.control_plane_operators["cloud-network-config"].principal_id
        role_definition_id = local.role_definition_ids.network_operator
      }
      kms-key-vault = {
        scope              = azurerm_key_vault.test.id
        principal_id       = local.control_plane_operators["kms"].principal_id
        role_definition_id = local.role_definition_ids.key_vault_crypto_user
      }
      data-plane-file-csi-subnet = {
        scope              = azurerm_subnet.worker_subnet.id
        principal_id       = local.data_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      data-plane-file-csi-nsg = {
        scope              = azurerm_network_security_group.test.id
        principal_id       = local.data_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      data-plane-file-csi-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.data_plane_operators["file-csi-driver"].principal_id
        role_definition_id = local.role_definition_ids.file_storage_operator
      }
      data-plane-image-registry-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = local.data_plane_operators["image-registry"].principal_id
        role_definition_id = local.role_definition_ids.image_registry_operator
      }
      service-vnet = {
        scope              = azurerm_virtual_network.test.id
        principal_id       = azurerm_user_assigned_identity.service.principal_id
        role_definition_id = local.role_definition_ids.service_managed_identity
      }
      service-nsg = {
        scope              = azurerm_network_security_group.test.id
        principal_id       = azurerm_user_assigned_identity.service.principal_id
        role_definition_id = local.role_definition_ids.service_managed_identity
      }
    }
  )
}

resource "azurerm_role_assignment" "test" {
  count = length(local.role_assignments)

  scope                            = values(local.role_assignments)[count.index].scope
  principal_id                     = values(local.role_assignments)[count.index].principal_id
  role_definition_id               = values(local.role_assignments)[count.index].role_definition_id
  principal_type                   = "ServicePrincipal"
  skip_service_principal_aad_check = true
}
 `, data.Locations.Primary, data.RandomInteger, data.RandomString)
}

func (r RedhatHcpOpenshiftClusterResource) basicWithDependencies(data acceptance.TestData, dependencies string) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_hcp_openshift_cluster" "test" {
  name                = "acctestarohcp%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  autoscaling {}

  cluster_image_registry {}

  ingress {}

  network {}

  version {
    id = "4.22"
  }

  etcd {
    data_encryption {
      key_management_mode = "CustomerManaged"

      customer_managed {
        key_management_service {
          vault_name = azurerm_key_vault.test.name
          visibility = "Public"

          active_key {
            name    = azurerm_key_vault_key.etcd_encryption_key.name
            version = azurerm_key_vault_key.etcd_encryption_key.version
          }
        }
      }
    }
  }

  platform {
    subnet_id                  = azurerm_subnet.worker_subnet.id
    vnet_integration_subnet_id = azurerm_subnet.vnet_integration_subnet.id
    network_security_group_id  = azurerm_network_security_group.test.id

    operators_authentication {
      user_assigned_identities {
        control_plane_operators = {
          for name, identity in local.control_plane_operators : name => identity.id
        }
        data_plane_operators = {
          for name, identity in local.data_plane_operators : name => identity.id
        }
        service_user_assigned_identity_id = azurerm_user_assigned_identity.service.id
      }
    }
  }

  identity {
    type = "UserAssigned"
    identity_ids = concat(
      [azurerm_user_assigned_identity.service.id],
      [for identity in azurerm_user_assigned_identity.control_plane_operator : identity.id],
    )
  }

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_subnet_network_security_group_association.worker,
    azurerm_subnet_network_security_group_association.vnet_integration,
%[3]s
  ]
}
  `, r.template(data), data.RandomInteger, dependencies)
}

func (r RedhatHcpOpenshiftClusterResource) basic(data acceptance.TestData) string {
	return r.basicWithDependencies(data, "")
}

func (r RedhatHcpOpenshiftNodePoolResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_hcp_openshift_node_pool" "test" {
  name                            = "acctestnp%[2]s"
  redhat_hcp_openshift_cluster_id = azurerm_redhat_hcp_openshift_cluster.test.id
  replicas                        = 1

  platform {
    os_disk {}

    vm_size   = "Standard_D4s_v3"
    subnet_id = azurerm_subnet.worker_subnet.id
  }

  version {
    id = "4.22.20"
  }
}
`, RedhatHcpOpenshiftClusterResource{}.basic(data), data.RandomString)
}
