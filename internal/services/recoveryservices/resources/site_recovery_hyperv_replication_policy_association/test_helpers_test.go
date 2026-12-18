// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package site_recovery_hyperv_replication_policy_association_test

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2025-04-01/virtualmachines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/recoveryservices/2024-04-01/vaultcertificates"
	"github.com/hashicorp/go-azure-sdk/resource-manager/recoveryservices/2025-08-01/vaults"
	"github.com/hashicorp/go-azure-sdk/resource-manager/recoveryservicessiterecovery/2024-04-01/replicationfabrics"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/recoveryservices/azuresdkhacks"
	recoveryservicesclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/recoveryservices/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const HostName = "acctest-nested-server"

type HyperVHostTestResource struct{}

func (r HyperVHostTestResource) PrepareHostTestSteps(data acceptance.TestData) (steps []acceptance.TestStep) {
	return []acceptance.TestStep{
		{
			Config: r.recovery(data),
			Check: acceptance.ComposeTestCheckFunc(
				// set the registration key value to environment variable.
				data.CheckWithClientForResource(r.generateHyperVHostRegistrationCert(func(xmlContent string) error {
					return os.Setenv("TF_VAR_hyperv_host_registration_key", xmlContent)
				}), "azurerm_site_recovery_services_vault_hyperv_site.test"),
			),
		},
		{
			Config: r.hyperVTemplate(data), // split complete template into two parts to reboot the server.
			Check: acceptance.ComposeTestCheckFunc(
				data.CheckWithClientForResource(r.virtualMachineExists, "azurerm_windows_virtual_machine.host"),
				data.CheckWithClientForResource(r.rebootVirtualMachine, "azurerm_windows_virtual_machine.host"),
			),
		},
		{
			Config: r.template(data),
		},
	}
}

func (HyperVHostTestResource) base(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

locals {
  rg_name              = "acctest-nested-rg-%[1]d"
  location             = "%[2]s"
  vn_name              = "acctest-nested-vn-%[1]d"
  ip_name              = "acctest-nested-ip-%[1]d"
  vm_name              = "acctest-nested-vm-%[1]d"
  nic_name             = "acctest-nested-nic-%[1]d"
  disk_name            = "acctest-nested-disk-%[1]d"
  keyvault_name        = "acctkv%[1]d"
  nsg_name             = "acctest-nested-nsg-%[1]d"
  recovery_vault_name  = "acctest-nested-recovery-vault-%[1]d"
  recovery_site_name   = "acctest-nested-recovery-site-%[1]d"
  admin_name           = "acctestadmin"
  admin_password       = "#D33p-7h0uGH7~42!"
  cert_name            = "acctestcert"
  storage_account_name = "acctestsa%[3]s"
}

resource "azurerm_resource_group" "hybrid" {
  name     = local.rg_name
  location = local.location
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (HyperVHostTestResource) generateHyperVHostRegistrationCert(callbackFunc func(xmlContent string) error) func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		client := recoveryservicesclient.From(clients).VaultCertificatesClient

		FabricId, err := replicationfabrics.ParseReplicationFabricID(state.ID)
		if err != nil {
			return fmt.Errorf("parsing: %+v", err)
		}

		input := azuresdkhacks.CertificateRequest{
			CreateOptions: &azuresdkhacks.CertificateCreateOptions{
				ValidityInHours: 120,
			},
		}

		ctx2, cancel := context.WithTimeout(ctx, 15*time.Minute)
		defer cancel()

		date := time.Now().Format("2-01-2006")
		name := fmt.Sprintf(`CN=CB_%s-%s-vaultcredentials`, FabricId.VaultName, date)
		id := vaultcertificates.NewCertificateID(FabricId.SubscriptionId, FabricId.ResourceGroupName, FabricId.VaultName, name)

		resp, err := client.Create(ctx2, id, input)
		if err != nil {
			return fmt.Errorf("creating: %+v", err)
		}

		if resp.Model == nil {
			return fmt.Errorf("retrieving %s: Model was nil", id)
		}

		detail, ok := resp.Model.Properties.(vaultcertificates.ResourceCertificateAndAadDetails)
		if !ok {
			return errors.New("unexpected response type")
		}

		vaultId := vaults.NewVaultID(id.SubscriptionId, id.ResourceGroupName, id.VaultName)

		vault, err := fetchRecoveryServicesVaultDetails(ctx2, recoveryservicesclient.From(clients).VaultsClient, vaultId)
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}

		fabric, err := fetchRecoveryServicesFabricDetails(ctx2, recoveryservicesclient.From(clients).FabricClient, *FabricId)
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}

		xmlContent, err := flattenHostRegistrationKeyXMLModel(id, vault, fabric, detail)
		if err != nil {
			return fmt.Errorf("flattening %s: %+v", id, err)
		}

		return callbackFunc(xmlContent)
	}
}

func (r HyperVHostTestResource) hyperVTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

variable "hyperv_host_registration_key" {
  type = string
}

resource "azurerm_virtual_network" "hybrid" {
  name                = local.vn_name
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.hybrid.location
  resource_group_name = azurerm_resource_group.hybrid.name
}

resource "azurerm_subnet" "hybrid" {
  name                 = "internal"
  resource_group_name  = azurerm_resource_group.hybrid.name
  virtual_network_name = azurerm_virtual_network.hybrid.name
  address_prefixes     = ["10.0.10.0/24"]
}

resource "azurerm_public_ip" "host" {
  name                = local.ip_name
  resource_group_name = azurerm_resource_group.hybrid.name
  location            = azurerm_resource_group.hybrid.location
  allocation_method   = "Static"
  sku                 = "Standard"
}

resource "azurerm_network_interface" "host" {
  name                = local.nic_name
  location            = azurerm_resource_group.hybrid.location
  resource_group_name = azurerm_resource_group.hybrid.name

  ip_forwarding_enabled = true

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.hybrid.id
    private_ip_address_allocation = "Dynamic"
    public_ip_address_id          = azurerm_public_ip.host.id
  }
}

resource "azurerm_windows_virtual_machine" "host" {
  name                = local.vm_name
  resource_group_name = azurerm_resource_group.hybrid.name
  location            = azurerm_resource_group.hybrid.location
  size                = "Standard_D8as_v5"
  admin_username      = local.admin_name
  admin_password      = local.admin_password

  computer_name = "nested-Host"

  network_interface_ids = [
    azurerm_network_interface.host.id,
  ]

  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Premium_LRS"
  }

  source_image_reference {
    publisher = "MicrosoftWindowsServer"
    offer     = "WindowsServer"
    sku       = "2022-Datacenter"
    version   = "latest"
  }

  identity {
    type = "SystemAssigned"
  }

  additional_unattend_content {
    setting = "AutoLogon"
    content = "<AutoLogon><Password><Value>${local.admin_password}</Value></Password><Enabled>true</Enabled><LogonCount>1</LogonCount><Username>${local.admin_name}</Username></AutoLogon>"
  }

  winrm_listener {
    protocol        = "Https"
    certificate_url = azurerm_key_vault_certificate.winrm.secret_id
  }

  secret {
    key_vault_id = azurerm_key_vault.hybrid.id

    certificate {
      store = "My"
      url   = azurerm_key_vault_certificate.winrm.secret_id
    }
  }

  connection {
    host     = self.public_ip_address
    type     = "winrm"
    user     = self.admin_username
    password = self.admin_password
    port     = 5986
    https    = true
    use_ntlm = true
    insecure = true
    timeout  = "60m"
  }

  provisioner "file" {
    content     = "${var.hyperv_host_registration_key}"
    destination = "c:/temp/hyperv-credential"
  }

  provisioner "remote-exec" { # setup HyperV could only be done by provisioner because CustomScriptExtension does not allow reboot the server.
    inline = [
      "powershell -command \"Set-NetConnectionProfile -InterfaceAlias Ethernet -NetworkCategory Private\"",
      "mkdir c:\\Disks",
      "mkdir C:\\Machines",
      "curl -o C:\\Disks\\VM1.vhd \"https://software-static.download.prss.microsoft.com/pr/download/17763.737.amd64fre.rs5_release_svc_refresh.190906-2324_server_serverdatacentereval_en-us_1.vhd\" -L",
      "curl -o C:\\AzureSiteRecoveryProvider.exe \"https://aka.ms/downloaddra_eus\" -L",
      "C:\\AzureSiteRecoveryProvider.exe /x:C:\\AzureSiteRecoveryProvider /q",
      "powershell -command \"Install-WindowsFeature -Name Hyper-V,Hyper-V-Powershell,Hyper-V-Tools -IncludeManagementTools\"",
    ]
  }

  lifecycle {
    ignore_changes = [tags, identity]
  }

}


%[2]s

%[3]s
`, r.recovery(data), r.keyVault(), r.securityGroup())
}

func (HyperVHostTestResource) keyVault() string {
	return `
data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "hybrid" {
  name                       = local.keyvault_name
  resource_group_name        = azurerm_resource_group.hybrid.name
  rbac_authorization_enabled = false
  location                   = azurerm_resource_group.hybrid.location
  sku_name                   = "standard"
  tenant_id                  = data.azurerm_client_config.current.tenant_id

  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = data.azurerm_client_config.current.object_id

    key_permissions = [
      "Backup",
      "Create",
      "Decrypt",
      "Delete",
      "Encrypt",
      "Get",
      "Import",
      "List",
      "Purge",
      "Recover",
      "Restore",
      "Sign",
      "UnwrapKey",
      "Update",
      "Verify",
      "WrapKey",
    ]

    secret_permissions = [
      "Backup",
      "Delete",
      "Get",
      "List",
      "Purge",
      "Recover",
      "Restore",
      "Set",
    ]

    certificate_permissions = [
      "Create",
      "Delete",
      "DeleteIssuers",
      "Get",
      "GetIssuers",
      "Import",
      "List",
      "ListIssuers",
      "ManageContacts",
      "ManageIssuers",
      "Purge",
      "SetIssuers",
      "Update",
    ]
  }

  enabled_for_deployment          = true
  enabled_for_template_deployment = true
}

resource "azurerm_key_vault_certificate" "winrm" {
  name         = local.cert_name
  key_vault_id = azurerm_key_vault.hybrid.id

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
      extended_key_usage = ["1.3.6.1.5.5.7.3.1"]

      key_usage = [
        "cRLSign",
        "dataEncipherment",
        "digitalSignature",
        "keyAgreement",
        "keyCertSign",
        "keyEncipherment",
      ]

      subject            = "CN=${local.vm_name}"
      validity_in_months = 12
    }
  }
}

`
}

func (HyperVHostTestResource) rebootVirtualMachine(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	ctx2, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	client := computeclient.From(clients).VirtualMachinesClient
	id, err := virtualmachines.ParseVirtualMachineID(state.ID)
	if err != nil {
		return err
	}

	if err := client.RestartThenPoll(ctx2, *id); err != nil {
		return fmt.Errorf("restarting %s: %+v", id, err)
	}

	return nil
}

func (r HyperVHostTestResource) recovery(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_recovery_services_vault" "test" {
  name                = local.recovery_vault_name
  location            = azurerm_resource_group.hybrid.location
  resource_group_name = azurerm_resource_group.hybrid.name
  sku                 = "Standard"
}

resource "azurerm_site_recovery_services_vault_hyperv_site" "test" {
  name              = local.recovery_site_name
  recovery_vault_id = azurerm_recovery_services_vault.test.id
}
`, r.base(data))
}

func (HyperVHostTestResource) securityGroup() string {
	return `
resource "azurerm_network_security_group" "hybrid" {
  name                = local.nsg_name
  location            = azurerm_resource_group.hybrid.location
  resource_group_name = azurerm_resource_group.hybrid.name

  security_rule {
    name                       = "allow-winrm"
    priority                   = 101
    direction                  = "Inbound"
    access                     = "Allow"
    protocol                   = "Tcp"
    source_port_range          = "*"
    destination_port_range     = "5986"
    source_address_prefix      = "*"
    destination_address_prefix = "*"
  }
}

resource "azurerm_network_interface_security_group_association" "hybrid" {
  network_interface_id      = azurerm_network_interface.host.id
  network_security_group_id = azurerm_network_security_group.hybrid.id
}
`
}

func (r HyperVHostTestResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
	%s
# register the server could only be done by CustomScriptExtension because it requires local admin to run.

resource "azurerm_storage_account" "hybrid" {
  name                     = local.storage_account_name
  resource_group_name      = azurerm_resource_group.hybrid.name
  location                 = azurerm_resource_group.hybrid.location
  account_tier             = "Standard"
  account_kind             = "StorageV2"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "hybrid" {
  name                  = "hyperv-setup"
  storage_account_id    = azurerm_storage_account.hybrid.id
  container_access_type = "private"
}

resource "azurerm_role_assignment" "hybrid" {
  scope                = azurerm_storage_account.hybrid.id
  role_definition_name = "Storage Blob Data Reader"
  principal_id         = azurerm_windows_virtual_machine.host.identity.0.principal_id
}

resource "azurerm_storage_blob" "setup_script" {
  name                 = "setup_script.ps1"
  storage_container_id = azurerm_storage_container.hybrid.id
  type                 = "Block"
  source_content       = <<EOF
	Set-VMHost -VirtualHardDiskPath c:\Disks -VirtualMachinePath c:\Machines
	New-VMSwitch -Name HyperV-NAT -SwitchType Internal
	$switchIndex=(Get-NetAdapter -Name "vEthernet (HyperV-NAT)").ifIndex
	New-NetIPAddress -IPAddress 192.168.0.1 -PrefixLength 24 -InterfaceIndex $switchIndex
	New-NetNat -Name HyperV-NAT -InternalIPInterfaceAddressPrefix 192.168.0.0/24
	Install-WindowsFeature -Name DHCP -IncludeManagementTools
	Add-DhcpServerv4Scope -Name "Hyper-V NAT" -StartRange 192.168.0.100 -EndRange 192.168.0.199 -SubnetMask 255.255.255.0 -LeaseDuration 0.00:59:00
	Set-DhcpServerv4OptionValue -ScopeId 192.168.0.0 -DnsServer 168.63.129.16 -Router 192.168.0.1
	New-NetFirewallRule -DisplayName "Allow all guest traffic" -Direction Inbound -RemoteAddress 192.168.0.0/24 -Profile Any -Action Allow
	New-VM -Name VM1 -Generation 1 -MemoryStartupBytes 16GB -BootDevice VHD -VHDPath C:\Disks\VM1.vhd -SwitchName HyperV-NAT
	Start-VM -Name VM1
	C:\AzureSiteRecoveryProvider\SETUPDR.EXE /i
	cd "C:\Program Files\Microsoft Azure Site Recovery Provider\"
	.\DRConfigurator.exe /r /Friendlyname "%[2]s" /Credentials "C:\temp\hyperv-credential"
	EOF
}

resource "azurerm_virtual_machine_extension" "script" {
  name                       = "setup-provider"
  publisher                  = "Microsoft.Compute"
  type                       = "CustomScriptExtension"
  type_handler_version       = "1.9"
  auto_upgrade_minor_version = true
  virtual_machine_id         = azurerm_windows_virtual_machine.host.id

  protected_settings = jsonencode(
    {
      "commandToExecute" = "powershell -ExecutionPolicy Unrestricted -File ${azurerm_storage_blob.setup_script.name}",
      "fileUris" = [
        azurerm_storage_blob.setup_script.url,
      ],
      "managedIdentity" = {}
    }
  )

  depends_on = [
    azurerm_role_assignment.hybrid
  ]
}
	`, r.hyperVTemplate(data), HostName)
}

func (HyperVHostTestResource) virtualMachineExists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	id, err := virtualmachines.ParseVirtualMachineID(state.ID)
	if err != nil {
		return err
	}

	ctx2, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	resp, err := computeclient.From(client).VirtualMachinesClient.Get(ctx2, *id, virtualmachines.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s does not exist", *id)
		}

		return fmt.Errorf("retiring Virtual Machine: %+v", err)
	}

	return nil
}

type aadDetailsXMLModel struct {
	AadAuthority             string `xml:"AadAuthority"`
	AadTenantId              string `xml:"AadTenantId"`
	ServicePrincipalClientId string `xml:"ServicePrincipalClientId"`
	AadVaultAudience         string `xml:"AadVaultAudience"`
	ArmManagementEndpoint    string `xml:"ArmManagementEndpoint"`
}

func fetchRecoveryServicesFabricDetails(ctx context.Context, client *replicationfabrics.ReplicationFabricsClient, id replicationfabrics.ReplicationFabricId) (*replicationfabrics.Fabric, error) {
	resp, err := client.Get(ctx, id, replicationfabrics.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return nil, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return resp.Model, nil
}

func fetchRecoveryServicesVaultDetails(ctx context.Context, client *vaults.VaultsClient, id vaults.VaultId) (*vaults.Vault, error) {
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return nil, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return resp.Model, nil
}

func flattenHostRegistrationKeyXMLModel(id vaultcertificates.CertificateId, vaultDetail *vaults.Vault, fabricDetails *replicationfabrics.Fabric, certDetails vaultcertificates.ResourceCertificateAndAadDetails) (string, error) {
	if vaultDetail == nil {
		return "", errors.New("vault was nil")
	}

	if fabricDetails == nil {
		return "", errors.New("fabric was nil")
	}

	xmlModel := hyperVHostRegistrationKeyXMLModel{
		XMLNSI: "http://www.w3.org/2001/XMLSchema-instance",
		XMLNS:  "http://schemas.datacontract.org/2004/07/Microsoft.Azure.Portal.RecoveryServices.Models.Common",
		VaultDetails: vaultDetailsXMLModel{
			SubscriptionId:    id.SubscriptionId,
			ResourceGroup:     id.ResourceGroupName,
			ResourceName:      id.VaultName,
			Location:          vaultDetail.Location,
			ResourceType:      vaultResourceType,
			ProviderNamespace: vaultProviderNameSpace,
		},
		ManagementCert: *certDetails.Certificate,
		Version:        xmlContentVersion,
		AadDetails: aadDetailsXMLModel{
			AadAuthority:             certDetails.AadAuthority,
			AadTenantId:              certDetails.AadTenantId,
			ServicePrincipalClientId: certDetails.ServicePrincipalClientId,
			ArmManagementEndpoint:    certDetails.AzureManagementEndpointAudience,
		},
		ChannelIntegrityKey: "",
	}

	if certDetails.ResourceId != nil {
		xmlModel.VaultDetails.ResourceId = *certDetails.ResourceId
	}

	if certDetails.AadAudience != nil {
		xmlModel.AadDetails.AadVaultAudience = *certDetails.AadAudience
	}

	if fabricDetails.Properties.InternalIdentifier != nil {
		xmlModel.SiteId = *fabricDetails.Properties.InternalIdentifier
	}

	if fabricDetails.Name != nil {
		xmlModel.SiteName = *fabricDetails.Name
	}

	if vaultDetail.Properties.PrivateEndpointStateForSiteRecovery != nil {
		xmlModel.PrivateEndpointStateForSiteRecovery = string(*vaultDetail.Properties.PrivateEndpointStateForSiteRecovery)
	}

	xmlResult, err := xml.Marshal(xmlModel)
	if err != nil {
		return "", fmt.Errorf("marshaling: %+v", err)
	}

	return xmlHeader + string(xmlResult), nil
}

type hyperVHostRegistrationKeyXMLModel struct {
	XMLName                             xml.Name             `xml:"RSVaultAsrCreds"`
	XMLNS                               string               `xml:"xmlns,attr"`
	XMLNSI                              string               `xml:"xmlns:i,attr"`
	VaultDetails                        vaultDetailsXMLModel `xml:"VaultDetails"`
	ManagementCert                      string               `xml:"ManagementCert"`
	Version                             string               `xml:"Version"`
	AadDetails                          aadDetailsXMLModel   `xml:"AadDetails"`
	ChannelIntegrityKey                 string               `xml:"ChannelIntegrityKey"`
	SiteId                              string               `xml:"SiteId"`
	SiteName                            string               `xml:"SiteName"`
	PrivateEndpointStateForSiteRecovery string               `xml:"PrivateEndpointStateForSiteRecovery"`
}

type vaultDetailsXMLModel struct {
	SubscriptionId    string `xml:"SubscriptionId"`
	ResourceGroup     string `xml:"ResourceGroup"`
	ResourceName      string `xml:"ResourceName"`
	ResourceId        int64  `xml:"ResourceId"`
	Location          string `xml:"Location"`
	ResourceType      string `xml:"ResourceType"`
	ProviderNamespace string `xml:"ProviderNamespace"`
}

const (
	vaultResourceType      string = "Vaults"
	vaultProviderNameSpace string = "Microsoft.RecoveryServices"
	xmlContentVersion      string = "2.0"
)

const xmlHeader string = `<?xml version="1.0" encoding="utf-8"?>`
