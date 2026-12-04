// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MssqlManagedInstanceLinkResource struct{}

func TestAccMssqlManagedInstanceLink_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partner_link_role").Exists(),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMssqlManagedInstanceLink_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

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

func TestAccMssqlManagedInstanceLink_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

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

func TestAccMssqlManagedInstanceLink_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (MssqlManagedInstanceLinkResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := distributedavailabilitygroups.ParseDistributedAvailabilityGroupID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := mssqlmanagedinstanceclient.From(client).ManagedInstanceDistributedAvailabilityGroupsClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r MssqlManagedInstanceLinkResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_instance_link" "test" {
  name                             = "acctest-link-%[2]d"
  managed_instance_id              = azurerm_mssql_managed_instance.test.id
  database_names                   = ["acctestdb"]
  instance_availability_group_name = "acctest-miag-%[2]d"
  partner_availability_group_name  = "acctest-sqlag-%[2]d"
  partner_endpoint                 = "TCP://10.0.1.4:5022"

  depends_on = [
    azurerm_virtual_machine_extension.prepare_sql_link,
  ]
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlManagedInstanceLinkResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_instance_link" "import" {
  name                             = azurerm_mssql_managed_instance_link.test.name
  managed_instance_id              = azurerm_mssql_managed_instance_link.test.managed_instance_id
  database_names                   = azurerm_mssql_managed_instance_link.test.database_names
  instance_availability_group_name = azurerm_mssql_managed_instance_link.test.instance_availability_group_name
  partner_availability_group_name  = azurerm_mssql_managed_instance_link.test.partner_availability_group_name
  partner_endpoint                 = azurerm_mssql_managed_instance_link.test.partner_endpoint
}
`, r.basic(data))
}

func (r MssqlManagedInstanceLinkResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_mssql_managed_instance_link" "test" {
  name                             = "acctest-link-%[2]d"
  managed_instance_id              = azurerm_mssql_managed_instance.test.id
  database_names                   = ["acctestdb"]
  instance_availability_group_name = "acctest-miag-%[2]d"
  partner_availability_group_name  = "acctest-sqlag-%[2]d"
  partner_endpoint                 = "TCP://10.0.1.4:5022"
  failover_mode                    = "None"
  instance_link_role               = "Secondary"
  replication_mode                 = "Sync"
  seeding_mode                     = "Automatic"

  depends_on = [
    azurerm_virtual_machine_extension.prepare_sql_link,
  ]
}
`, r.template(data), data.RandomInteger)
}

func (MssqlManagedInstanceLinkResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      /* Due to the creation of unmanaged Microsoft.Network/networkIntentPolicies in this service,
      prevent_deletion_if_contains_resources has been added here to allow the test resources to be
      deleted until this can be properly investigated
      tracked by https://github.com/hashicorp/terraform-provider-azurerm/issues/28540
      */
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-sql-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
}

resource "azurerm_subnet" "mi" {
  name                 = "acctest-mi-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/24"]

  delegation {
    name = "managedinstancedelegation"

    service_delegation {
      name    = "Microsoft.Sql/managedInstances"
      actions = ["Microsoft.Network/virtualNetworks/subnets/join/action", "Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action", "Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action"]
    }
  }
}

resource "azurerm_subnet" "sql" {
  name                 = "acctest-sql-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.1.0/24"]
}

resource "azurerm_network_security_group" "mi" {
  name                = "acctest-mi-nsg-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_network_security_rule" "allow_management_inbound" {
  name                        = "allow_management_inbound"
  priority                    = 106
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_ranges     = ["9000", "9003", "1438", "1440", "1452"]
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_misubnet_inbound" {
  name                        = "allow_misubnet_inbound"
  priority                    = 200
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "10.0.0.0/24"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_health_probe_inbound" {
  name                        = "allow_health_probe_inbound"
  priority                    = 300
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "AzureLoadBalancer"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_tds_inbound" {
  name                        = "allow_tds_inbound"
  priority                    = 1000
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "1433"
  source_address_prefix       = "VirtualNetwork"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_redirect_inbound" {
  name                        = "allow_redirect_inbound"
  priority                    = 1100
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "11000-11999"
  source_address_prefix       = "VirtualNetwork"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_geodr_inbound" {
  name                        = "allow_geodr_inbound"
  priority                    = 1200
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "5022"
  source_address_prefix       = "VirtualNetwork"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "deny_all_inbound" {
  name                        = "deny_all_inbound"
  priority                    = 4096
  direction                   = "Inbound"
  access                      = "Deny"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_management_outbound" {
  name                        = "allow_management_outbound"
  priority                    = 110
  direction                   = "Outbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_ranges     = ["80", "443", "12000"]
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_misubnet_outbound" {
  name                        = "allow_misubnet_outbound"
  priority                    = 200
  direction                   = "Outbound"
  access                      = "Allow"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "*"
  destination_address_prefix  = "10.0.0.0/24"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_redirect_outbound" {
  name                        = "allow_redirect_outbound"
  priority                    = 1100
  direction                   = "Outbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "11000-11999"
  source_address_prefix       = "VirtualNetwork"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "allow_geodr_outbound" {
  name                        = "allow_geodr_outbound"
  priority                    = 1200
  direction                   = "Outbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "5022"
  source_address_prefix       = "VirtualNetwork"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_network_security_rule" "deny_all_outbound" {
  name                        = "deny_all_outbound"
  priority                    = 4096
  direction                   = "Outbound"
  access                      = "Deny"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.mi.name
}

resource "azurerm_route_table" "mi" {
  name                = "acctest-mi-rt-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  route {
    name           = "subnet-to-vnetlocal"
    address_prefix = "10.0.0.0/24"
    next_hop_type  = "VnetLocal"
  }

  depends_on = [
    azurerm_subnet.mi,
  ]

  lifecycle {
    ignore_changes = ["route"]
  }
}

resource "azurerm_subnet_network_security_group_association" "mi" {
  subnet_id                 = azurerm_subnet.mi.id
  network_security_group_id = azurerm_network_security_group.mi.id
}

resource "azurerm_subnet_route_table_association" "mi" {
  subnet_id      = azurerm_subnet.mi.id
  route_table_id = azurerm_route_table.mi.id
}

# The service needs time to remove the network intent policy before test teardown updates the subnet.
resource "time_sleep" "wait_for_sql_mi_subnet_settle" {
  depends_on = [
    azurerm_network_security_rule.allow_management_inbound,
    azurerm_network_security_rule.allow_misubnet_inbound,
    azurerm_network_security_rule.allow_health_probe_inbound,
    azurerm_network_security_rule.allow_tds_inbound,
    azurerm_network_security_rule.allow_redirect_inbound,
    azurerm_network_security_rule.allow_geodr_inbound,
    azurerm_network_security_rule.deny_all_inbound,
    azurerm_network_security_rule.allow_management_outbound,
    azurerm_network_security_rule.allow_misubnet_outbound,
    azurerm_network_security_rule.allow_redirect_outbound,
    azurerm_network_security_rule.allow_geodr_outbound,
    azurerm_network_security_rule.deny_all_outbound,
    azurerm_route_table.mi,
    azurerm_subnet_network_security_group_association.mi,
    azurerm_subnet_route_table_association.mi,
  ]

  destroy_duration = "15m"
}

resource "azurerm_mssql_managed_instance" "test" {
  name                = "acctestsqlserver%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  database_format    = "SQLServer2022"
  license_type       = "BasePrice"
  sku_name           = "GP_Gen5"
  storage_size_in_gb = 32
  subnet_id          = azurerm_subnet.mi.id
  vcores             = 4

  administrator_login          = "missadministrator"
  administrator_login_password = "NCC-1701-D"

  depends_on = [
    azurerm_subnet_network_security_group_association.mi,
    azurerm_subnet_route_table_association.mi,
    time_sleep.wait_for_sql_mi_subnet_settle,
  ]
}

resource "azurerm_public_ip" "sql" {
  name                = "acctest-pip-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  allocation_method   = "Static"
  sku                 = "Standard"
}

resource "azurerm_network_interface" "sql" {
  name                = "acctest-nic-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.sql.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "10.0.1.4"
    public_ip_address_id          = azurerm_public_ip.sql.id
  }
}

resource "azurerm_windows_virtual_machine" "sql" {
  name                 = "acctsql%[3]s"
  resource_group_name  = azurerm_resource_group.test.name
  location             = azurerm_resource_group.test.location
  size                 = "Standard_D2s_v7"
  admin_username       = "adminuser"
  admin_password       = "P@ssw0rd1234!"
  disk_controller_type = "NVMe"

  network_interface_ids = [
    azurerm_network_interface.sql.id,
  ]

  identity {
    type = "SystemAssigned"
  }

  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Standard_LRS"
  }

  source_image_reference {
    publisher = "MicrosoftSQLServer"
    offer     = "sql2022-ws2022"
    sku       = "sqldev-gen2"
    version   = "latest"
  }
}

resource "azurerm_mssql_virtual_machine" "sql" {
  virtual_machine_id               = azurerm_windows_virtual_machine.sql.id
  sql_license_type                 = "PAYG"
  sql_connectivity_port            = 1433
  sql_connectivity_type            = "PRIVATE"
  sql_connectivity_update_password = "P@ssw0rd1234!"
  sql_connectivity_update_username = "sqladmin"
}

resource "azurerm_role_assignment" "sql_mi_contributor" {
  scope                = azurerm_mssql_managed_instance.test.id
  role_definition_name = "SQL Managed Instance Contributor"
  principal_id         = azurerm_windows_virtual_machine.sql.identity[0].principal_id
}

locals {
  prepare_sql_script = templatefile("testdata/prepare_sql_link.ps1.tftpl", {
    mi_id       = azurerm_mssql_managed_instance.test.id
    mi_name     = azurerm_mssql_managed_instance.test.name
    mi_fqdn     = azurerm_mssql_managed_instance.test.fqdn
    sql_ag_name = "acctest-sqlag-%[1]d"
    mi_ag_name  = "acctest-miag-%[1]d"
    dag_name    = "acctest-link-%[1]d"
  })
}

resource "azurerm_virtual_machine_extension" "prepare_sql_link" {
  name                 = "prepare-sql-link"
  virtual_machine_id   = azurerm_windows_virtual_machine.sql.id
  publisher            = "Microsoft.Compute"
  type                 = "CustomScriptExtension"
  type_handler_version = "1.10"

  protected_settings = jsonencode({
    commandToExecute = "powershell.exe -NoProfile -ExecutionPolicy Bypass -Command \"$p='C:\\prepare-mi-link.ps1'; $m=[IO.MemoryStream]::new([Convert]::FromBase64String('${base64gzip(local.prepare_sql_script)}')); $g=[IO.Compression.GZipStream]::new($m,[IO.Compression.CompressionMode]::Decompress); $r=[IO.StreamReader]::new($g,[Text.Encoding]::UTF8); [IO.File]::WriteAllText($p,$r.ReadToEnd()); & $p\""
  })

  depends_on = [
    azurerm_mssql_managed_instance.test,
    azurerm_mssql_virtual_machine.sql,
    azurerm_role_assignment.sql_mi_contributor,
  ]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
