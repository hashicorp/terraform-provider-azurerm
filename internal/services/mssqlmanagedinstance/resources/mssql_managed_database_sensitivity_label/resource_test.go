// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabasesensitivitylabels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MssqlManagedDatabaseSensitivityLabelResource struct{}

func TestAccMssqlManagedDatabaseSensitivityLabel_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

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

func TestAccMssqlManagedDatabaseSensitivityLabel_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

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

func TestAccMssqlManagedDatabaseSensitivityLabel_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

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

func TestAccMssqlManagedDatabaseSensitivityLabel_informationType(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.informationType(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMssqlManagedDatabaseSensitivityLabel_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_database_sensitivity_label", "test")
	r := MssqlManagedDatabaseSensitivityLabelResource{}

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
			Config: r.updated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.informationType(data),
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

func (MssqlManagedDatabaseSensitivityLabelResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := manageddatabasesensitivitylabels.ParseSensitivityLabelSensitivityLabelSourceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := mssqlmanagedinstanceclient.From(client).ManagedDatabaseSensitivityLabelsClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}

		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (MssqlManagedDatabaseSensitivityLabelResource) template(data acceptance.TestData) string {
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
  name     = "acctestRG-sqlmi-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
}

resource "azurerm_subnet" "test" {
  name                 = "subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/24"]

  delegation {
    name = "managedinstancedelegation"

    service_delegation {
      name = "Microsoft.Sql/managedInstances"
      actions = [
        "Microsoft.Network/virtualNetworks/subnets/join/action",
        "Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action",
        "Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action",
      ]
    }
  }
}

resource "azurerm_network_security_group" "test" {
  name                = "acctest-nsg-%[1]d"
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
}

resource "azurerm_network_security_rule" "allow_public_endpoint_inbound" {
  name                        = "allow_public_endpoint_inbound"
  priority                    = 1300
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "Tcp"
  source_port_range           = "*"
  destination_port_range      = "3342"
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  resource_group_name         = azurerm_resource_group.test.name
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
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
  network_security_group_name = azurerm_network_security_group.test.name
}

resource "azurerm_route_table" "test" {
  name                = "acctest-rt-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  route {
    name           = "subnet-to-vnetlocal"
    address_prefix = "10.0.0.0/24"
    next_hop_type  = "VnetLocal"
  }

  depends_on = [
    azurerm_subnet.test,
  ]

  lifecycle {
    ignore_changes = [route]
  }
}

resource "azurerm_subnet_network_security_group_association" "test" {
  subnet_id                 = azurerm_subnet.test.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_subnet_route_table_association" "test" {
  subnet_id      = azurerm_subnet.test.id
  route_table_id = azurerm_route_table.test.id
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
    azurerm_network_security_rule.allow_public_endpoint_inbound,
    azurerm_network_security_rule.deny_all_inbound,
    azurerm_network_security_rule.allow_management_outbound,
    azurerm_network_security_rule.allow_misubnet_outbound,
    azurerm_network_security_rule.allow_redirect_outbound,
    azurerm_network_security_rule.allow_geodr_outbound,
    azurerm_network_security_rule.deny_all_outbound,
    azurerm_route_table.test,
    azurerm_subnet_network_security_group_association.test,
    azurerm_subnet_route_table_association.test,
  ]

  destroy_duration = "15m"
}

resource "azurerm_mssql_managed_instance" "test" {
  name                = "acctestsqlmi%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location

  license_type                 = "BasePrice"
  public_data_endpoint_enabled = true
  sku_name                     = "GP_Gen5"
  storage_size_in_gb           = 32
  subnet_id                    = azurerm_subnet.test.id
  vcores                       = 4

  administrator_login          = "missadministrator"
  administrator_login_password = "NCC-1701-D"

  depends_on = [
    azurerm_subnet_network_security_group_association.test,
    azurerm_subnet_route_table_association.test,
    time_sleep.wait_for_sql_mi_subnet_settle,
  ]
}

resource "azurerm_mssql_managed_database" "test" {
  name                = "acctest-db-%[1]d"
  managed_instance_id = azurerm_mssql_managed_instance.test.id
}

resource "azurerm_resource_deployment_script_azure_power_shell" "test" {
  name                = "acctest-rdsaps-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  version             = "12.3"
  retention_interval  = "P1D"
  cleanup_preference  = "Always"
  timeout             = "PT30M"

  environment_variable {
    name  = "SQL_HOST"
    value = replace(azurerm_mssql_managed_instance.test.fqdn, "${azurerm_mssql_managed_instance.test.name}.", "${azurerm_mssql_managed_instance.test.name}.public.")
  }

  environment_variable {
    name  = "SQL_DATABASE"
    value = azurerm_mssql_managed_database.test.name
  }

  environment_variable {
    name  = "SQL_USER"
    value = azurerm_mssql_managed_instance.test.administrator_login
  }

  environment_variable {
    name         = "SQL_PASSWORD"
    secure_value = azurerm_mssql_managed_instance.test.administrator_login_password
  }

  script_content = <<EOF
$ErrorActionPreference = 'Stop'
Set-PSRepository -Name PSGallery -InstallationPolicy Trusted
Install-Module -Name SqlServer -Force -AllowClobber -Scope CurrentUser -Confirm:$false
Import-Module SqlServer

$query = @"
IF NOT EXISTS (SELECT * FROM sys.schemas WHERE name = 'SalesLT')
  EXEC('CREATE SCHEMA SalesLT');
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'Customer' AND schema_id = SCHEMA_ID('SalesLT'))
  CREATE TABLE SalesLT.Customer (
    EmailAddress NVARCHAR(128),
    FirstName NVARCHAR(128),
    LastName NVARCHAR(128)
  );
"@

for ($i = 1; $i -le 5; $i++) {
  try {
    Invoke-Sqlcmd -ServerInstance "$env:SQL_HOST,3342" -Database $env:SQL_DATABASE -Username $env:SQL_USER -Password $env:SQL_PASSWORD -TrustServerCertificate -Query $query -ErrorAction Stop
    break
  } catch {
    Write-Warning "Attempt $i failed: $_"
    if ($i -eq 5) { throw }
    Start-Sleep -Seconds 15
  }
}
EOF

  depends_on = [
    azurerm_mssql_managed_database.test,
  ]
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r MssqlManagedDatabaseSensitivityLabelResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "test" {
  column_name         = "EmailAddress"
  managed_database_id = azurerm_mssql_managed_database.test.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  label_name          = "Confidential"

  depends_on = [
    azurerm_resource_deployment_script_azure_power_shell.test,
  ]
}
`, r.template(data))
}

func (r MssqlManagedDatabaseSensitivityLabelResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "import" {
  column_name         = azurerm_mssql_managed_database_sensitivity_label.test.column_name
  managed_database_id = azurerm_mssql_managed_database_sensitivity_label.test.managed_database_id
  schema_name         = azurerm_mssql_managed_database_sensitivity_label.test.schema_name
  table_name          = azurerm_mssql_managed_database_sensitivity_label.test.table_name
  label_name          = azurerm_mssql_managed_database_sensitivity_label.test.label_name
}
`, r.basic(data))
}

func (r MssqlManagedDatabaseSensitivityLabelResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "test" {
  column_name         = "EmailAddress"
  managed_database_id = azurerm_mssql_managed_database.test.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  label_name          = "Highly Confidential"
  information_type    = "Email"
  information_type_id = "b7732f83-4fc9-4d68-bb8a-2f279b8ba46b"
  label_id            = "bf91e08c-f4f0-478a-b016-25164b2a65ff"
  rank                = "High"

  depends_on = [
    azurerm_resource_deployment_script_azure_power_shell.test,
  ]
}
`, r.template(data))
}

func (r MssqlManagedDatabaseSensitivityLabelResource) updated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "test" {
  column_name         = "EmailAddress"
  managed_database_id = azurerm_mssql_managed_database.test.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  label_name          = "Restricted"
  information_type    = "Contact Information"
  information_type_id = "e1f0e0f7-2b5a-4f52-85b9-8c929b75d35a"
  label_id            = "cf91e08c-f4f0-478a-b016-25164b2a65ff"
  rank                = "Critical"

  depends_on = [
    azurerm_resource_deployment_script_azure_power_shell.test,
  ]
}
`, r.template(data))
}

func (r MssqlManagedDatabaseSensitivityLabelResource) informationType(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_managed_database_sensitivity_label" "test" {
  column_name         = "EmailAddress"
  managed_database_id = azurerm_mssql_managed_database.test.id
  schema_name         = "SalesLT"
  table_name          = "Customer"
  information_type    = "Email"

  depends_on = [
    azurerm_resource_deployment_script_azure_power_shell.test,
  ]
}
`, r.template(data))
}
