// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_datastore_datalake_gen2_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/datastore"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	machinelearningclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MachineLearningDatastoreDatalakeGen2Resource struct{}

func TestAccMachineLearningDataStoreDataLakeGen2_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_machine_learning_datastore_datalake_gen2", "test")
	r := MachineLearningDatastoreDatalakeGen2Resource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataLakeGen2Basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMachineLearningDataStoreDataLakeGen2_spn(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_machine_learning_datastore_datalake_gen2", "test")
	r := MachineLearningDatastoreDatalakeGen2Resource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataLakeGen2Spn(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("client_secret"),
	})
}

func TestAccMachineLearningDataStoreDataLakeGen2_crossSubStorageAccount(t *testing.T) {
	if os.Getenv("ARM_SUBSCRIPTION_ID_ALT") == "" {
		t.Skip("ARM_SUBSCRIPTION_ID_ALT not set")
	}

	data := acceptance.BuildTestData(t, "azurerm_machine_learning_datastore_datalake_gen2", "test")
	r := MachineLearningDatastoreDatalakeGen2Resource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataLakeGen2CrossSubStorageAccount(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccMachineLearningDataStoreDataLakeGen2_Update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_machine_learning_datastore_datalake_gen2", "test")
	r := MachineLearningDatastoreDatalakeGen2Resource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataLakeGen2Basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("client_secret"),
		{
			Config: r.dataLakeGen2Spn(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("client_secret"),
	})
}

func TestAccMachineLearningDataStoreDataLakeGen2_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_machine_learning_datastore_datalake_gen2", "test")
	r := MachineLearningDatastoreDatalakeGen2Resource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dataLakeGen2Basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func (r MachineLearningDatastoreDatalakeGen2Resource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	dataStoreClient := machinelearningclient.From(client).Datastore
	id, err := datastore.ParseDataStoreID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := dataStoreClient.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving Machine Learning Data Store %q: %+v", state.ID, err)
	}

	return pointer.To(resp.Model.Properties != nil), nil
}

func (r MachineLearningDatastoreDatalakeGen2Resource) dataLakeGen2Basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_storage_container" "test" {
  name                  = "acctestcontainer%[2]d"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "private"
}

resource "azurerm_machine_learning_datastore_datalake_gen2" "test" {
  name                 = "accdatastore%[2]d"
  workspace_id         = azurerm_machine_learning_workspace.test.id
  storage_container_id = azurerm_storage_container.test.id
}
`, template, data.RandomInteger)
}

func (r MachineLearningDatastoreDatalakeGen2Resource) dataLakeGen2Spn(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_storage_container" "test" {
  name                  = "acctestcontainer%[2]d"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "private"
}
resource "azuread_application" "test" {
  display_name = "acctestspa-%[2]d"
}

resource "azuread_service_principal" "test" {
  client_id = azuread_application.test.client_id
}

resource "azuread_service_principal_password" "test" {
  service_principal_id = azuread_service_principal.test.id
}

resource "azurerm_machine_learning_datastore_datalake_gen2" "test" {
  name                 = "accdatastore%[2]d"
  workspace_id         = azurerm_machine_learning_workspace.test.id
  storage_container_id = azurerm_storage_container.test.id
  tenant_id            = azuread_service_principal.test.application_tenant_id
  client_id            = azuread_service_principal.test.client_id
  client_secret        = azuread_service_principal_password.test.value
}
`, template, data.RandomInteger)
}

func (r MachineLearningDatastoreDatalakeGen2Resource) dataLakeGen2CrossSubStorageAccount(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_storage_container" "test" {
  name                  = "acctestcontainer%[2]d"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "private"
}

resource "azurerm_machine_learning_datastore_datalake_gen2" "test" {
  name                 = "acctestdatastore%[2]d"
  workspace_id         = azurerm_machine_learning_workspace.test.id
  storage_container_id = azurerm_storage_container.test.id
}

provider "azurerm-alt" {
  subscription_id = "%[3]s"

  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

resource "azurerm_resource_group" "testalt" {
  provider = azurerm-alt
  name     = "acctestRG-alt-%[2]d"
  location = "%[4]s"
}

resource "azurerm_storage_account" "testalt" {
  provider                 = azurerm-alt
  name                     = "acctestsaalt%[5]d"
  location                 = azurerm_resource_group.testalt.location
  resource_group_name      = azurerm_resource_group.testalt.name
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "testalt" {
  provider              = azurerm-alt
  name                  = "acctestcontaineralt%[5]d"
  storage_account_id    = azurerm_storage_account.testalt.id
  container_access_type = "private"
}

resource "azurerm_machine_learning_datastore_datalake_gen2" "crosssub" {
  name                 = "acctestdcrosssub%[5]d"
  workspace_id         = azurerm_machine_learning_workspace.test.id
  storage_container_id = azurerm_storage_container.testalt.id
}
	`, template, data.RandomInteger, os.Getenv("ARM_SUBSCRIPTION_ID_ALT"), data.Locations.Primary, data.RandomIntOfLength(10))
}

func (r MachineLearningDatastoreDatalakeGen2Resource) requiresImport(data acceptance.TestData) string {
	template := r.dataLakeGen2Basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_machine_learning_datastore_datalake_gen2" "import" {
  name                 = azurerm_machine_learning_datastore_datalake_gen2.test.name
  workspace_id         = azurerm_machine_learning_datastore_datalake_gen2.test.workspace_id
  storage_container_id = azurerm_machine_learning_datastore_datalake_gen2.test.storage_container_id
}
`, template)
}

func (r MachineLearningDatastoreDatalakeGen2Resource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    application_insights {
      disable_generated_rule = true
    }
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-ml-%[1]d"
  location = "%[2]s"
}

resource "azurerm_application_insights" "test" {
  name                = "acctestai-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  application_type    = "web"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestvault%[3]s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id

  sku_name = "standard"

  purge_protection_enabled   = true
  soft_delete_retention_days = 7
}

resource "azurerm_key_vault_access_policy" "test" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.current.tenant_id
  object_id    = data.azurerm_client_config.current.object_id

  key_permissions = [
    "Create",
    "Get",
    "Delete",
    "Purge",
  ]
}

resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%[3]s"
  location                 = azurerm_resource_group.test.location
  resource_group_name      = azurerm_resource_group.test.name
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_machine_learning_workspace" "test" {
  name                    = "acctest-MLW-%[1]d"
  location                = azurerm_resource_group.test.location
  resource_group_name     = azurerm_resource_group.test.name
  application_insights_id = azurerm_application_insights.test.id
  key_vault_id            = azurerm_key_vault.test.id
  storage_account_id      = azurerm_storage_account.test.id

  identity {
    type = "SystemAssigned"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}
