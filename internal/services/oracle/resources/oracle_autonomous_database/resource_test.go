// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_autonomous_database_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/resources/oracle_autonomous_database"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type AdbsRegularResource struct{}

func (a AdbsRegularResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := autonomousdatabases.ParseAutonomousDatabaseID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := oracleclient.From(client).OracleClient.AutonomousDatabases.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving adbs %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func TestAccAdbsRegularResource_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("ocid").Exists(),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_dbWorkloadAJD(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dbWorkload(data, "AJD", ""),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("character_set").HasValue("AL32UTF8"),
				check.That(data.ResourceName).Key("national_character_set").HasValue("AL16UTF16"),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_ajdInvalidCharacterSet(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.dbWorkload(data, "AJD", `character_set = "AL32UTF8"`),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`character_set` cannot be set when `db_workload` is `AJD`"),
		},
		{
			Config:      r.dbWorkload(data, "AJD", `national_character_set = "AL16UTF16"`),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`national_character_set` cannot be set when `db_workload` is `AJD`"),
		},
	})
}

func TestAccAdbsRegularResource_requiredCharacterSets(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.dbWorkload(data, "OLTP", `national_character_set = "AL16UTF16"`),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`character_set` must be set when `db_workload` is not `AJD`"),
		},
		{
			Config:      r.dbWorkload(data, "OLTP", `character_set = "AL32UTF8"`),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`national_character_set` must be set when `db_workload` is not `AJD`"),
		},
		{
			Config:             r.dbWorkload(data, "OLTP", `character_set          = "AL32UTF8" national_character_set = "AL16UTF16"`),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
	})
}

func TestAccAdbsRegularResource_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_update(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_updateBackupSchedule(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
		{
			Config: r.updateBackupSchedule(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_updatePublicAccess(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.publicAccess(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
		{
			Config: r.publicAccessUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_publicAccess(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.publicAccess(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("admin_password"),
	})
}

func TestAccAdbsRegularResource_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, oracle_autonomous_database.Resource{}.ResourceType(), "test")
	r := AdbsRegularResource{}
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

func (a AdbsRegularResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`


%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "LicenseIncluded"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = true
  data_storage_size_in_tbs         = 1
  db_workload                      = "OLTP"
  admin_password                   = "TestPass#2024#"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  subnet_id                        = azurerm_subnet.test.id
  virtual_network_id               = azurerm_virtual_network.test.id
}
`, a.template(data), data.RandomInteger, data.Locations.Primary)
}

func (a AdbsRegularResource) dbWorkload(data acceptance.TestData, workload, additionalConfig string) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "LicenseIncluded"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = true
  data_storage_size_in_tbs         = 1
  db_workload                      = "%[4]s"
  admin_password                   = "TestPass#2024#"
  db_version                       = "19c"
  %[5]s
  subnet_id          = azurerm_subnet.test.id
  virtual_network_id = azurerm_virtual_network.test.id
}
`, a.template(data), data.RandomInteger, data.Locations.Primary, workload, additionalConfig)
}

func (a AdbsRegularResource) complete(data acceptance.TestData) string {
	timeOfBackup := time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)

	return fmt.Sprintf(`

%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "BringYourOwnLicense"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = false
  data_storage_size_in_tbs         = 1
  maintenance_patch_level          = "Early"
  db_workload                      = "OLTP"
  admin_password                   = "TestPass#2024#"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  customer_contacts                = ["test@test.com"]
  subnet_id                        = azurerm_subnet.test.id
  virtual_network_id               = azurerm_virtual_network.test.id
  allowed_ips                      = []
  long_term_backup_schedule {
    repeat_cadence           = "Monthly"
    time_of_backup           = "%[4]s"
    retention_period_in_days = 200
    enabled                  = true
  }
}
`, a.template(data), data.RandomInteger, data.Locations.Primary, timeOfBackup)
}

func (a AdbsRegularResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 3
  license_model                    = "LicenseIncluded"
  backup_retention_period_in_days  = 30
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  maintenance_patch_level          = "Early"
  mtls_connection_required         = true
  data_storage_size_in_tbs         = 1
  db_workload                      = "OLTP"
  admin_password                   = "TestPass$2024$"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  subnet_id                        = azurerm_subnet.test.id
  virtual_network_id               = azurerm_virtual_network.test.id
}
`, a.template(data), data.RandomInteger, data.Locations.Primary)
}

func (a AdbsRegularResource) updateBackupSchedule(data acceptance.TestData) string {
	timeOfBackup := time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)

	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name = "OFake%[2]d"

  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "BringYourOwnLicense"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = false
  data_storage_size_in_tbs         = 1
  db_workload                      = "OLTP"
  admin_password                   = "TestPass#2024#"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  subnet_id                        = azurerm_subnet.test.id
  virtual_network_id               = azurerm_virtual_network.test.id
  long_term_backup_schedule {
    repeat_cadence           = "Weekly"
    time_of_backup           = "%[4]s"
    retention_period_in_days = 198
    enabled                  = true
  }
}
`, a.template(data), data.RandomInteger, data.Locations.Primary, timeOfBackup)
}

func (a AdbsRegularResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_oracle_autonomous_database" "import" {
  name                             = azurerm_oracle_autonomous_database.test.name
  display_name                     = azurerm_oracle_autonomous_database.test.display_name
  resource_group_name              = azurerm_oracle_autonomous_database.test.resource_group_name
  location                         = azurerm_oracle_autonomous_database.test.location
  compute_model                    = azurerm_oracle_autonomous_database.test.compute_model
  compute_count                    = azurerm_oracle_autonomous_database.test.compute_count
  license_model                    = azurerm_oracle_autonomous_database.test.license_model
  backup_retention_period_in_days  = azurerm_oracle_autonomous_database.test.backup_retention_period_in_days
  auto_scaling_enabled             = azurerm_oracle_autonomous_database.test.auto_scaling_enabled
  auto_scaling_for_storage_enabled = azurerm_oracle_autonomous_database.test.auto_scaling_for_storage_enabled
  mtls_connection_required         = azurerm_oracle_autonomous_database.test.mtls_connection_required
  data_storage_size_in_tbs         = azurerm_oracle_autonomous_database.test.data_storage_size_in_tbs
  db_workload                      = azurerm_oracle_autonomous_database.test.db_workload
  admin_password                   = azurerm_oracle_autonomous_database.test.admin_password
  db_version                       = azurerm_oracle_autonomous_database.test.db_version
  character_set                    = azurerm_oracle_autonomous_database.test.character_set
  national_character_set           = azurerm_oracle_autonomous_database.test.national_character_set
  subnet_id                        = azurerm_oracle_autonomous_database.test.subnet_id
  virtual_network_id               = azurerm_oracle_autonomous_database.test.virtual_network_id
}
`, a.basic(data))
}

func (a AdbsRegularResource) publicAccess(data acceptance.TestData) string {
	return fmt.Sprintf(`


%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "BringYourOwnLicense"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = true
  data_storage_size_in_tbs         = 1
  db_workload                      = "OLTP"
  admin_password                   = "TestPass#2024#"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  allowed_ips                      = ["140.204.126.129"]
}
`, a.basicTemplate(data), data.RandomInteger, data.Locations.Primary)
}

func (a AdbsRegularResource) publicAccessUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`


%s

provider "azurerm" {
  features {}
}

resource "azurerm_oracle_autonomous_database" "test" {
  name                             = "OFake%[2]d"
  display_name                     = "OFake%[2]d"
  resource_group_name              = azurerm_resource_group.test.name
  location                         = "%[3]s"
  compute_model                    = "ECPU"
  compute_count                    = 2
  license_model                    = "BringYourOwnLicense"
  backup_retention_period_in_days  = 12
  auto_scaling_enabled             = false
  auto_scaling_for_storage_enabled = false
  mtls_connection_required         = true
  data_storage_size_in_tbs         = 1
  db_workload                      = "OLTP"
  admin_password                   = "TestPass$2024$"
  db_version                       = "19c"
  character_set                    = "AL32UTF8"
  national_character_set           = "AL16UTF16"
  allowed_ips                      = ["140.204.126.129", "140.204.124.130"]
}
`, a.basicTemplate(data), data.RandomInteger, data.Locations.Primary)
}

func (a AdbsRegularResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest%[1]d_vnet"
  address_space       = ["10.0.0.0/16"]
  location            = "%[2]s"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                 = "eacctest%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.1.0/24"]

  delegation {
    name = "delegation"

    service_delegation {
      actions = [
        "Microsoft.Network/networkinterfaces/*",
        "Microsoft.Network/virtualNetworks/subnets/join/action",
      ]
      name = "Oracle.Database/networkAttachments"
    }
  }
}

`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (a AdbsRegularResource) basicTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
