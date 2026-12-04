// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package snapshot_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-02/snapshots"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type SnapshotResource struct{}

func TestAccSnapshot_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.fromManagedDisk(data),
		},
	}, "")
}

func TestAccSnapshot_fromManagedDisk(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.fromManagedDisk(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_networkAccessPolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.networkAccessPolicy(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_networkAccessPolicyAllowPrivate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.networkAccessPolicyAllowPrivate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_publicNetworkAccess(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.publicNetworkAccess(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.fromManagedDisk(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_snapshot"),
		},
	})
}

func TestAccSnapshot_encryption(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.encryption(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
		{
			Config: r.encryptionUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.fromManagedDisk(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
		{
			Config: r.fromManagedDiskUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_extendingManagedDisk(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.extendingManagedDisk(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_fromExistingSnapshot(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "second")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.fromExistingSnapshot(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri", "source_resource_id"),
	})
}

func TestAccSnapshot_importCompleteStorageAccountId(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.importCompleteStorageAccountId(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("storage_account_id").Exists(),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_incrementalEnabled(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.incrementalEnabled(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_trustedLaunch(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "test")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.trustedLaunch(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("trusted_launch_enabled").HasValue("true"),
			),
		},
		data.ImportStep("source_uri"),
	})
}

func TestAccSnapshot_copyStart(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_snapshot", "target")
	r := SnapshotResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.copyStart(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("source_resource_id"),
	})
}

func (t SnapshotResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := snapshots.ParseSnapshotID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := computeclient.From(clients).SnapshotsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving Compute Shared Image Gallery %q", id)
	}

	return pointer.To(resp.Model != nil), nil
}

func (SnapshotResource) fromManagedDisk(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                          = "acctestss_%d"
  location                      = azurerm_resource_group.test.location
  resource_group_name           = azurerm_resource_group.test.name
  create_option                 = "Copy"
  source_uri                    = azurerm_managed_disk.test.id
  public_network_access_enabled = true
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r SnapshotResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_snapshot" "import" {
  name                = azurerm_snapshot.test.name
  location            = azurerm_snapshot.test.location
  resource_group_name = azurerm_snapshot.test.resource_group_name
  create_option       = azurerm_snapshot.test.create_option
  source_uri          = azurerm_snapshot.test.source_uri
}
`, r.fromManagedDisk(data))
}

func (SnapshotResource) fromManagedDiskUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                          = "acctestss_%d"
  location                      = azurerm_resource_group.test.location
  resource_group_name           = azurerm_resource_group.test.name
  create_option                 = "Copy"
  source_uri                    = azurerm_managed_disk.test.id
  network_access_policy         = "AllowAll"
  public_network_access_enabled = true

  tags = {
    Hello = "World"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (SnapshotResource) encryptionTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      recover_soft_deleted_key_vaults       = false
      purge_soft_delete_on_destroy          = false
      purge_soft_deleted_keys_on_destroy    = false
      purge_soft_deleted_secrets_on_destroy = false
    }
  }
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = "${azurerm_resource_group.test.location}"
  resource_group_name  = "${azurerm_resource_group.test.name}"
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%s"
  location                   = "${azurerm_resource_group.test.location}"
  resource_group_name        = "${azurerm_resource_group.test.name}"
  rbac_authorization_enabled = false
  tenant_id                  = "${data.azurerm_client_config.current.tenant_id}"
  purge_protection_enabled   = true

  sku_name = "standard"

  access_policy {
    tenant_id = "${data.azurerm_client_config.current.tenant_id}"
    object_id = "${data.azurerm_client_config.current.object_id}"

    key_permissions = [
      "Create",
      "Delete",
      "Get",
      "Purge",
      "GetRotationPolicy",
    ]

    secret_permissions = [
      "Delete",
      "Get",
      "Set",
    ]
  }

  enabled_for_disk_encryption = true
}

resource "azurerm_key_vault_key" "test" {
  name         = "generated-certificate"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]
}

resource "azurerm_key_vault_secret" "test" {
  name         = "secret-sauce"
  value        = "szechuan"
  key_vault_id = azurerm_key_vault.test.id
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomString)
}

func (r SnapshotResource) encryption(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_snapshot" "test" {
  name                = "acctestss_%d"
  location            = "${azurerm_resource_group.test.location}"
  resource_group_name = "${azurerm_resource_group.test.name}"
  create_option       = "Copy"
  source_uri          = "${azurerm_managed_disk.test.id}"
  disk_size_gb        = "20"

  encryption_settings {
    disk_encryption_key {
      secret_url      = "${azurerm_key_vault_secret.test.id}"
      source_vault_id = "${azurerm_key_vault.test.id}"
    }

    key_encryption_key {
      key_url         = "${azurerm_key_vault_key.test.id}"
      source_vault_id = "${azurerm_key_vault.test.id}"
    }
  }
}
`, r.encryptionTemplate(data), data.RandomInteger)
}

func (r SnapshotResource) encryptionUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_key_vault" "test2" {
  name                       = "acctestkv2%[2]s"
  location                   = "${azurerm_resource_group.test.location}"
  resource_group_name        = "${azurerm_resource_group.test.name}"
  rbac_authorization_enabled = false
  tenant_id                  = "${data.azurerm_client_config.current.tenant_id}"
  purge_protection_enabled   = true

  sku_name = "standard"

  access_policy {
    tenant_id = "${data.azurerm_client_config.current.tenant_id}"
    object_id = "${data.azurerm_client_config.current.object_id}"

    key_permissions = [
      "Create",
      "Delete",
      "Get",
      "Purge",
      "GetRotationPolicy",
    ]

    secret_permissions = [
      "Delete",
      "Get",
      "Set",
    ]
  }

  enabled_for_disk_encryption = true
}

resource "azurerm_key_vault_key" "test2" {
  name         = "generated-certificate"
  key_vault_id = azurerm_key_vault.test2.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]
}

resource "azurerm_key_vault_secret" "test2" {
  name         = "secret-sauce"
  value        = "szechuan"
  key_vault_id = azurerm_key_vault.test2.id
}

resource "azurerm_snapshot" "test" {
  name                = "acctestss_%[3]d"
  location            = "${azurerm_resource_group.test.location}"
  resource_group_name = "${azurerm_resource_group.test.name}"
  create_option       = "Copy"
  source_uri          = "${azurerm_managed_disk.test.id}"
  disk_size_gb        = "20"

  encryption_settings {
    disk_encryption_key {
      secret_url      = "${azurerm_key_vault_secret.test2.id}"
      source_vault_id = "${azurerm_key_vault.test2.id}"
    }

    key_encryption_key {
      key_url         = "${azurerm_key_vault_key.test2.id}"
      source_vault_id = "${azurerm_key_vault.test2.id}"
    }
  }
}
`, r.encryptionTemplate(data), data.RandomString, data.RandomInteger)
}

func (SnapshotResource) extendingManagedDisk(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                          = "acctestss_%d"
  location                      = azurerm_resource_group.test.location
  resource_group_name           = azurerm_resource_group.test.name
  create_option                 = "Copy"
  source_uri                    = azurerm_managed_disk.test.id
  disk_size_gb                  = "20"
  public_network_access_enabled = false
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (SnapshotResource) fromExistingSnapshot(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "original" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "first" {
  name                = "acctestss1_%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  create_option       = "Copy"
  source_uri          = azurerm_managed_disk.original.id
}

resource "azurerm_snapshot" "second" {
  name                = "acctestss2_%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  create_option       = "Copy"
  source_resource_id  = azurerm_snapshot.first.id
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (SnapshotResource) importCompleteStorageAccountId(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[3]s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestdisk-%[1]d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "1"
}

resource "azurerm_managed_disk_sas_token" "test" {
  managed_disk_id     = azurerm_managed_disk.test.id
  duration_in_seconds = 3600
  access_level        = "Read"
}

resource "azurerm_storage_account" "test" {
  name                     = "acctest%[2]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "test" {
  name                  = "accteststoragecontainer"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "private"
}

resource "azurerm_storage_blob" "test" {
  name                 = "acctestblob.vhd"
  storage_container_id = azurerm_storage_container.test.id
  type                 = "Page"
  source_uri           = azurerm_managed_disk_sas_token.test.sas_url
}

resource "azurerm_snapshot" "test" {
  name                = "acctestsnapshot-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  create_option       = "Import"
  source_uri          = azurerm_storage_blob.test.id
  storage_account_id  = azurerm_storage_account.test.id
  disk_size_gb        = 10
}
`, data.RandomInteger, data.RandomString, data.Locations.Primary)
}

func (SnapshotResource) incrementalEnabled(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[2]d"
  location = "%[1]s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%[2]d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                = "acctestss_%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  create_option       = "Copy"
  source_uri          = azurerm_managed_disk.test.id
  incremental_enabled = true
}
`, data.Locations.Primary, data.RandomInteger)
}

func (SnapshotResource) trustedLaunch(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_platform_image" "test" {
  location  = "%[2]s"
  publisher = "Canonical"
  offer     = "0001-com-ubuntu-server-jammy"
  sku       = "22_04-lts-gen2"
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_managed_disk" "test" {
  name                   = "acctestd-%[1]d"
  location               = azurerm_resource_group.test.location
  resource_group_name    = azurerm_resource_group.test.name
  os_type                = "Linux"
  create_option          = "FromImage"
  image_reference_id     = data.azurerm_platform_image.test.id
  storage_account_type   = "Standard_LRS"
  hyper_v_generation     = "V2"
  trusted_launch_enabled = true
}

resource "azurerm_snapshot" "test" {
  name                = "acctestss_%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  create_option       = "Copy"
  source_uri          = azurerm_managed_disk.test.id
}
`, data.RandomInteger, data.Locations.Primary)
}

func (SnapshotResource) networkAccessPolicy(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                  = "acctestss_%d"
  location              = azurerm_resource_group.test.location
  resource_group_name   = azurerm_resource_group.test.name
  create_option         = "Copy"
  source_uri            = azurerm_managed_disk.test.id
  network_access_policy = "AllowAll"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (SnapshotResource) networkAccessPolicyAllowPrivate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_disk_access" "test" {
  name                = "acctestDA-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                  = "acctestss_%d"
  location              = azurerm_resource_group.test.location
  resource_group_name   = azurerm_resource_group.test.name
  disk_access_id        = azurerm_disk_access.test.id
  create_option         = "Copy"
  source_uri            = azurerm_managed_disk.test.id
  network_access_policy = "AllowPrivate"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (SnapshotResource) publicNetworkAccess(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "test" {
  name                 = "acctestmd-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = "10"
}

resource "azurerm_snapshot" "test" {
  name                          = "acctestss_%d"
  location                      = azurerm_resource_group.test.location
  resource_group_name           = azurerm_resource_group.test.name
  create_option                 = "Copy"
  source_uri                    = azurerm_managed_disk.test.id
  public_network_access_enabled = false
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (t SnapshotResource) copyStart(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "source" {
  name     = "acctestRG-snap-src-%d"
  location = "%s"
}

resource "azurerm_managed_disk" "source" {
  name                 = "acctestdisk-src-%d"
  location             = azurerm_resource_group.source.location
  resource_group_name  = azurerm_resource_group.source.name
  storage_account_type = "Standard_LRS"
  create_option        = "Empty"
  disk_size_gb         = 1
}

resource "azurerm_snapshot" "source" {
  name                = "acctestsnap-src-%d"
  location            = azurerm_resource_group.source.location
  resource_group_name = azurerm_resource_group.source.name
  create_option       = "Copy"
  source_uri          = azurerm_managed_disk.source.id
  incremental_enabled = true
}

resource "azurerm_resource_group" "target" {
  name     = "acctestRG-snap-tgt-%d"
  location = "%s"
}

resource "azurerm_snapshot" "target" {
  name                          = "acctestsnap-tgt-%d"
  location                      = azurerm_resource_group.target.location
  resource_group_name           = azurerm_resource_group.target.name
  create_option                 = "CopyStart"
  source_resource_id            = azurerm_snapshot.source.id
  incremental_enabled           = true
  public_network_access_enabled = false
}
`, data.RandomInteger, data.Locations.Primary,
		data.RandomInteger, data.RandomInteger,
		data.RandomInteger, data.Locations.Secondary,
		data.RandomInteger)
}
