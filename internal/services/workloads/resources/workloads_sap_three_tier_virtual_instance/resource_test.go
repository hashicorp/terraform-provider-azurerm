// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package workloads_sap_three_tier_virtual_instance_test

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/workloads/2024-09-01/sapvirtualinstances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	workloadsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/workloads/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type WorkloadsSapThreeTierVirtualInstanceResource struct{}

func TestAccWorkloadsSAPThreeTierVirtualInstance_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_workloads_sap_three_tier_virtual_instance", "test")
	r := WorkloadsSapThreeTierVirtualInstanceResource{}
	sapVISNameSuffix := RandomInt()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
	})
}

func TestAccWorkloadsSAPThreeTierVirtualInstance_customImage(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_workloads_sap_three_tier_virtual_instance", "test")
	r := WorkloadsSapThreeTierVirtualInstanceResource{}
	sapVISNameSuffix := RandomInt()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - sets up the source image the resource needs, before the resource itself
			Config: r.sourceImagePrep(data),
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.generalizeSourceVirtualMachine(), "azurerm_linux_virtual_machine.source"),
			),
		},
		{
			Config: r.customImage(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
	})
}

func TestAccWorkloadsSAPThreeTierVirtualInstance_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_workloads_sap_three_tier_virtual_instance", "test")
	r := WorkloadsSapThreeTierVirtualInstanceResource{}
	sapVISNameSuffix := RandomInt()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data, sapVISNameSuffix),
			ExpectError: acceptance.RequiresImportError(data.ResourceType),
		},
	})
}

func TestAccWorkloadsSAPThreeTierVirtualInstance_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_workloads_sap_three_tier_virtual_instance", "test")
	r := WorkloadsSapThreeTierVirtualInstanceResource{}
	sapVISNameSuffix := RandomInt()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
	})
}

func TestAccWorkloadsSAPThreeTierVirtualInstance_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_workloads_sap_three_tier_virtual_instance", "test")
	r := WorkloadsSapThreeTierVirtualInstanceResource{}
	sapVISNameSuffix := RandomInt()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
		{
			Config: r.update(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
		{
			Config: r.complete(data, sapVISNameSuffix),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(
			"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
			"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.os_profile.0.ssh_private_key",
		),
	})
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := sapvirtualinstances.ParseSapVirtualInstanceID(state.ID)
	if err != nil {
		return nil, err
	}

	client := workloadsclient.From(clients).SAPVirtualInstances
	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "tls_private_key" "test" {
  algorithm = "RSA"
  rsa_bits  = 4096
}

data "tls_public_key" "test" {
  private_key_pem = tls_private_key.test.private_key_pem
}

data "azurerm_subscription" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-sapvis-%d"
  location = "%s"
}

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctest-uai-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_role_assignment" "test" {
  scope                = data.azurerm_subscription.current.id
  role_definition_name = "Azure Center for SAP solutions service role"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%d"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                                          = "acctest-subnet-%d"
  resource_group_name                           = azurerm_resource_group.test.name
  virtual_network_name                          = azurerm_virtual_network.test.name
  address_prefixes                              = ["10.0.2.0/24"]
  private_endpoint_network_policies             = "Disabled"
  private_link_service_network_policies_enabled = true
  service_endpoint {
    service = "Microsoft.Storage"
  }
}

resource "azurerm_resource_group" "app" {
  name     = "acctestRG-sapapp-%d"
  location = "%s"

  depends_on = [
    azurerm_subnet.test
  ]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger, data.RandomInteger, data.Locations.Primary)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) generalizeSourceVirtualMachine() func(context.Context, sdk.ClientProvider, *pluginsdk.InstanceState) error {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		client := computeclient.From(clients).VirtualMachinesClient

		id, err := virtualmachines.ParseVirtualMachineID(state.ID)
		if err != nil {
			return err
		}

		if _, ok := ctx.Deadline(); !ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, 15*time.Minute)
			defer cancel()
		}

		log.Printf("[DEBUG] Deallocating %s..", *id)
		if err := client.DeallocateThenPoll(ctx, *id, virtualmachines.DefaultDeallocateOperationOptions()); err != nil {
			return fmt.Errorf("deallocating %s: %+v", *id, err)
		}

		log.Printf("[DEBUG] Generalizing %s..", *id)
		if _, err = client.Generalize(ctx, *id); err != nil {
			return fmt.Errorf("generalizing %s: %+v", *id, err)
		}

		return nil
	}
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) sourceImagePrep(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "azurerm_network_interface" "source" {
  name                = "acctest-nic-source-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.test.id
    private_ip_address_allocation = "Dynamic"
  }
}

resource "azurerm_linux_virtual_machine" "source" {
  name                            = "acctest-vm-source-%d"
  location                        = azurerm_resource_group.test.location
  resource_group_name             = azurerm_resource_group.test.name
  size                            = "Standard_D2s_v3"
  admin_username                  = "testAdmin"
  disable_password_authentication = true

  network_interface_ids = [
    azurerm_network_interface.source.id,
  ]

  admin_ssh_key {
    username   = "testAdmin"
    public_key = data.tls_public_key.test.public_key_openssh
  }

  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Standard_LRS"
  }

  source_image_reference {
    offer     = "RHEL-SAP-HA"
    publisher = "RedHat"
    sku       = "86sapha-gen2"
    version   = "latest"
  }

  # deprovisioning too early races with (and permanently corrupts) the VM Agent's own
  # initial provisioning handshake with Azure on this image, so wait for the agent to be
  # up and give it a buffer before deprovisioning
  custom_data = base64encode(<<-EOT
#!/bin/bash
for i in $(seq 1 60); do
  if systemctl is-active waagent >/dev/null 2>&1; then
    sleep 60
    break
  fi
  sleep 5
done
waagent -force -deprovision+user
EOT
  )
}
`, r.template(data), data.RandomInteger, data.RandomInteger)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) sourceImageTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_shared_image_gallery" "test" {
  name                = "acctestsig%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_role_assignment" "gallery_reader" {
  scope                = azurerm_shared_image_gallery.test.id
  role_definition_name = "Reader"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_shared_image" "test" {
  name                = "acctest-image-%d"
  gallery_name        = azurerm_shared_image_gallery.test.name
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  os_type             = "Linux"
  hyper_v_generation  = "V2"

  identifier {
    publisher = "AccTesPublisher%d"
    offer     = "AccTesOffer%d"
    sku       = "AccTesSku%d"
  }
}

resource "azurerm_shared_image_version" "test" {
  name                = "0.0.1"
  gallery_name        = azurerm_shared_image.test.gallery_name
  image_name          = azurerm_shared_image.test.name
  resource_group_name = azurerm_shared_image.test.resource_group_name
  location            = azurerm_shared_image.test.location
  managed_image_id    = azurerm_linux_virtual_machine.source.id

  target_region {
    name                   = azurerm_shared_image.test.location
    regional_replica_count = 1
  }
}
`, r.sourceImagePrep(data), data.RandomInteger, data.RandomInteger, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) customImage(data acceptance.TestData, sapVISNameSuffix int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_workloads_sap_three_tier_virtual_instance" "test" {
  name                        = "X%d"
  resource_group_name         = azurerm_resource_group.test.name
  location                    = azurerm_resource_group.test.location
  environment                 = "NonProd"
  sap_product                 = "S4HANA"
  managed_resource_group_name = "acctestManagedRG%d"
  app_location                = azurerm_resource_group.app.location
  sap_fqdn                    = "sap.bpaas.com"

  three_tier_configuration {
    app_resource_group_name = azurerm_resource_group.app.name

    application_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"
        source_image_id      = azurerm_shared_image_version.test.id

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    central_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"
        source_image_id      = azurerm_shared_image_version.test.id

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    database_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_E16ds_v4"
        source_image_id      = azurerm_shared_image_version.test.id

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }
  }

  identity {
    type = "UserAssigned"

    identity_ids = [
      azurerm_user_assigned_identity.test.id,
    ]
  }

  depends_on = [
    azurerm_role_assignment.test,
    azurerm_role_assignment.gallery_reader,
  ]
}
`, r.sourceImageTemplate(data), sapVISNameSuffix, data.RandomInteger)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) basic(data acceptance.TestData, sapVISNameSuffix int) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "azurerm_workloads_sap_three_tier_virtual_instance" "test" {
  name                        = "X%d"
  resource_group_name         = azurerm_resource_group.test.name
  location                    = azurerm_resource_group.test.location
  environment                 = "NonProd"
  sap_product                 = "S4HANA"
  managed_resource_group_name = "acctestManagedRG%d"
  app_location                = azurerm_resource_group.app.location
  sap_fqdn                    = "sap.bpaas.com"

  three_tier_configuration {
    app_resource_group_name = azurerm_resource_group.app.name

    application_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    central_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    database_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_E16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }
  }

  identity {
    type = "UserAssigned"

    identity_ids = [
      azurerm_user_assigned_identity.test.id,
    ]
  }

  depends_on = [
    azurerm_role_assignment.test
  ]
}
`, r.template(data), sapVISNameSuffix, data.RandomInteger)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) requiresImport(data acceptance.TestData, sapVISNameSuffix int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_workloads_sap_three_tier_virtual_instance" "import" {
  name                        = azurerm_workloads_sap_three_tier_virtual_instance.test.name
  resource_group_name         = azurerm_workloads_sap_three_tier_virtual_instance.test.resource_group_name
  location                    = azurerm_workloads_sap_three_tier_virtual_instance.test.location
  environment                 = azurerm_workloads_sap_three_tier_virtual_instance.test.environment
  sap_product                 = azurerm_workloads_sap_three_tier_virtual_instance.test.sap_product
  managed_resource_group_name = azurerm_workloads_sap_three_tier_virtual_instance.test.managed_resource_group_name
  app_location                = azurerm_workloads_sap_three_tier_virtual_instance.test.app_location
  sap_fqdn                    = "sap.bpaas.com"

  three_tier_configuration {
    app_resource_group_name = azurerm_resource_group.app.name

    application_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    central_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    database_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_E16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }
  }

  identity {
    type = "UserAssigned"

    identity_ids = [
      azurerm_user_assigned_identity.test.id,
    ]
  }

  depends_on = [
    azurerm_role_assignment.test
  ]
}
`, r.basic(data, sapVISNameSuffix))
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) complete(data acceptance.TestData, sapVISNameSuffix int) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "azurerm_workloads_sap_three_tier_virtual_instance" "test" {
  name                                  = "X%d"
  resource_group_name                   = azurerm_resource_group.test.name
  location                              = azurerm_resource_group.test.location
  environment                           = "NonProd"
  sap_product                           = "S4HANA"
  managed_resource_group_name           = "acctestManagedRG%d"
  app_location                          = azurerm_resource_group.app.location
  sap_fqdn                              = "sap.bpaas.com"
  managed_resources_network_access_type = "Private"

  three_tier_configuration {
    app_resource_group_name = azurerm_resource_group.app.name
    secondary_ip_enabled    = true

    application_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    central_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    database_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id
      database_type  = "HANA"

      virtual_machine_configuration {
        virtual_machine_size = "Standard_E16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }

      disk_volume_configuration {
        volume_name     = "hana/data"
        number_of_disks = 3
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "hana/log"
        number_of_disks = 3
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "hana/shared"
        number_of_disks = 1
        size_in_gb      = 256
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "usr/sap"
        number_of_disks = 1
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "backup"
        number_of_disks = 2
        size_in_gb      = 256
        sku_name        = "StandardSSD_LRS"
      }

      disk_volume_configuration {
        volume_name     = "os"
        number_of_disks = 1
        size_in_gb      = 64
        sku_name        = "StandardSSD_LRS"
      }
    }

    resource_names {
      application_server {
        availability_set_name = "appAvSet"

        virtual_machine {
          host_name               = "apphostName0"
          os_disk_name            = "app0osdisk"
          virtual_machine_name    = "appvm0"
          network_interface_names = ["appnic0"]

          data_disk {
            volume_name = "default"
            names       = ["app0disk0"]
          }
        }
      }

      central_server {
        availability_set_name = "csAvSet"

        load_balancer {
          name                            = "ascslb"
          backend_pool_names              = ["ascsBackendPool"]
          frontend_ip_configuration_names = ["ascsip0"]
          health_probe_names              = ["ascsHealthProbe"]
        }

        virtual_machine {
          host_name               = "ascshostName"
          os_disk_name            = "ascsosdisk"
          virtual_machine_name    = "ascsvm"
          network_interface_names = ["ascsnic"]

          data_disk {
            volume_name = "default"
            names       = ["ascsdisk"]
          }
        }
      }

      database_server {
        availability_set_name = "dbAvSet"

        load_balancer {
          name                            = "dblb"
          backend_pool_names              = ["dbBackendPool"]
          frontend_ip_configuration_names = ["dbip"]
          health_probe_names              = ["dbHealthProbe"]
        }

        virtual_machine {
          host_name               = "dbprhost"
          os_disk_name            = "dbprosdisk"
          virtual_machine_name    = "dbvmpr"
          network_interface_names = ["dbprnic"]

          data_disk {
            volume_name = "hanaData"
            names       = ["hanadatapr0", "hanadatapr1"]
          }

          data_disk {
            volume_name = "hanaLog"
            names       = ["hanalogpr0", "hanalogpr1", "hanalogpr2"]
          }

          data_disk {
            volume_name = "usrSap"
            names       = ["usrsappr0"]
          }

          data_disk {
            volume_name = "hanaShared"
            names       = ["hanasharedpr0", "hanasharedpr1"]
          }
        }
      }

      shared_storage {
        account_name          = "sharedtestsa%s"
        private_endpoint_name = "testPE%s"
      }
    }

    transport_create_and_mount {
      resource_group_id    = azurerm_resource_group.app.id
      storage_account_name = "transsa%s"
    }
  }

  identity {
    type = "UserAssigned"

    identity_ids = [
      azurerm_user_assigned_identity.test.id,
    ]
  }

  tags = {
    Env = "Test"
  }

  depends_on = [
    azurerm_role_assignment.test
  ]
}
`, r.template(data), sapVISNameSuffix, data.RandomInteger, data.RandomString, data.RandomString, data.RandomString)
}

func (r WorkloadsSapThreeTierVirtualInstanceResource) update(data acceptance.TestData, sapVISNameSuffix int) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "azurerm_workloads_sap_three_tier_virtual_instance" "test" {
  name                                  = "X%d"
  resource_group_name                   = azurerm_resource_group.test.name
  location                              = azurerm_resource_group.test.location
  environment                           = "NonProd"
  sap_product                           = "S4HANA"
  managed_resource_group_name           = "acctestManagedRG%d"
  app_location                          = azurerm_resource_group.app.location
  sap_fqdn                              = "sap.bpaas.com"
  managed_resources_network_access_type = "Public"

  three_tier_configuration {
    app_resource_group_name = azurerm_resource_group.app.name
    secondary_ip_enabled    = true

    application_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    central_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id

      virtual_machine_configuration {
        virtual_machine_size = "Standard_D16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }
    }

    database_server_configuration {
      instance_count = 1
      subnet_id      = azurerm_subnet.test.id
      database_type  = "HANA"

      virtual_machine_configuration {
        virtual_machine_size = "Standard_E16ds_v4"

        image {
          offer     = "RHEL-SAP-HA"
          publisher = "RedHat"
          sku       = "86sapha-gen2"
          version   = "latest"
        }

        os_profile {
          admin_username  = "testAdmin"
          ssh_private_key = tls_private_key.test.private_key_pem
          ssh_public_key  = data.tls_public_key.test.public_key_openssh
        }
      }

      disk_volume_configuration {
        volume_name     = "hana/data"
        number_of_disks = 3
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "hana/log"
        number_of_disks = 3
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "hana/shared"
        number_of_disks = 1
        size_in_gb      = 256
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "usr/sap"
        number_of_disks = 1
        size_in_gb      = 128
        sku_name        = "Premium_LRS"
      }

      disk_volume_configuration {
        volume_name     = "backup"
        number_of_disks = 2
        size_in_gb      = 256
        sku_name        = "StandardSSD_LRS"
      }

      disk_volume_configuration {
        volume_name     = "os"
        number_of_disks = 1
        size_in_gb      = 64
        sku_name        = "StandardSSD_LRS"
      }
    }

    resource_names {
      application_server {
        availability_set_name = "appAvSet"

        virtual_machine {
          host_name               = "apphostName0"
          os_disk_name            = "app0osdisk"
          virtual_machine_name    = "appvm0"
          network_interface_names = ["appnic0"]

          data_disk {
            volume_name = "default"
            names       = ["app0disk0"]
          }
        }
      }

      central_server {
        availability_set_name = "csAvSet"

        load_balancer {
          name                            = "ascslb"
          backend_pool_names              = ["ascsBackendPool"]
          frontend_ip_configuration_names = ["ascsip0"]
          health_probe_names              = ["ascsHealthProbe"]
        }

        virtual_machine {
          host_name               = "ascshostName"
          os_disk_name            = "ascsosdisk"
          virtual_machine_name    = "ascsvm"
          network_interface_names = ["ascsnic"]

          data_disk {
            volume_name = "default"
            names       = ["ascsdisk"]
          }
        }
      }

      database_server {
        availability_set_name = "dbAvSet"

        load_balancer {
          name                            = "dblb"
          backend_pool_names              = ["dbBackendPool"]
          frontend_ip_configuration_names = ["dbip"]
          health_probe_names              = ["dbHealthProbe"]
        }

        virtual_machine {
          host_name               = "dbprhost"
          os_disk_name            = "dbprosdisk"
          virtual_machine_name    = "dbvmpr"
          network_interface_names = ["dbprnic"]

          data_disk {
            volume_name = "hanaData"
            names       = ["hanadatapr0", "hanadatapr1"]
          }

          data_disk {
            volume_name = "hanaLog"
            names       = ["hanalogpr0", "hanalogpr1", "hanalogpr2"]
          }

          data_disk {
            volume_name = "usrSap"
            names       = ["usrsappr0"]
          }

          data_disk {
            volume_name = "hanaShared"
            names       = ["hanasharedpr0", "hanasharedpr1"]
          }
        }
      }

      shared_storage {
        account_name          = "sharedtestsa%s"
        private_endpoint_name = "testPE%s"
      }
    }

    transport_create_and_mount {
      resource_group_id    = azurerm_resource_group.app.id
      storage_account_name = "transsa%s"
    }
  }

  depends_on = [
    azurerm_role_assignment.test
  ]
}
`, r.template(data), sapVISNameSuffix, data.RandomInteger, data.RandomString, data.RandomString, data.RandomString)
}

func RandomInt() int {
	rand.NewSource(time.Now().UnixNano())
	return rand.Intn(90) + 10
}
