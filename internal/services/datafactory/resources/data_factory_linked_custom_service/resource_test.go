// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_custom_service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataFactoryLinkedCustomServiceResource struct{}

func TestAccDataFactoryLinkedCustomService_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccDataFactoryLinkedCustomService_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func TestAccDataFactoryLinkedCustomService_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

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

func TestAccDataFactoryLinkedCustomService_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func TestAccDataFactoryLinkedCustomService_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
		{
			Config: r.basicWithStandaloneIntegrationRuntime(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func TestAccDataFactoryLinkedCustomService_web(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.web(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func TestAccDataFactoryLinkedCustomService_search(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.search(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func TestAccDataFactoryLinkedCustomService_fileStorageTypeProperties(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_custom_service", "test")
	r := DataFactoryLinkedCustomServiceResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.fileStorage(data, "share1"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClient(r.checkTypeProperty("serviceEndpoint")),
				data.CheckWithClient(r.checkTypeProperty("fileShare")),
			),
		},
		data.ImportStep("type_properties_json"),
		{
			Config: r.fileStorage(data, "share2"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClient(r.checkTypeProperty("serviceEndpoint")),
				data.CheckWithClient(r.checkTypeProperty("fileShare")),
			),
		},
		data.ImportStep("type_properties_json"),
	})
}

func (t DataFactoryLinkedCustomServiceResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := linkedservices.ParseLinkedServiceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := datafactoryclient.From(clients).LinkedServicesClient.Get(ctx, *id, linkedservices.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil && resp.Model.Id != nil), nil
}

func (r DataFactoryLinkedCustomServiceResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "AzureBlobStorage"
  type_properties_json = <<JSON
{
  "connectionString": "${azurerm_storage_account.test.primary_connection_string}"
}
JSON
}
`, r.template(data), data.RandomInteger)
}

func (r DataFactoryLinkedCustomServiceResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_factory_linked_custom_service" "import" {
  name                 = azurerm_data_factory_linked_custom_service.test.name
  data_factory_id      = azurerm_data_factory_linked_custom_service.test.data_factory_id
  type                 = azurerm_data_factory_linked_custom_service.test.type
  type_properties_json = azurerm_data_factory_linked_custom_service.test.type_properties_json
}
`, r.basic(data))
}

func (r DataFactoryLinkedCustomServiceResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

%s

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "AzureBlobStorage"
  description          = "test description"
  type_properties_json = <<JSON
{
  "connectionString":"${azurerm_storage_account.test.primary_connection_string}"
}
JSON

  integration_runtime {
    name = azurerm_data_factory_integration_runtime_azure_ssis.test.name
    parameters = {
      "Key" : "value"
    }
  }

  additional_properties = {
    foo = "test1"
    bar = "test2"
  }

  annotations = [
    "test1",
    "test2",
    "test3"
  ]

  parameters = {
    "foo" : "bar"
    "Env" : "Test"
  }
}
`, r.template(data), r.integrationRuntime(), data.RandomInteger)
}

func (r DataFactoryLinkedCustomServiceResource) basicWithStandaloneIntegrationRuntime(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

%s

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "AzureBlobStorage"
  type_properties_json = <<JSON
{
  "connectionString": "${azurerm_storage_account.test.primary_connection_string}"
}
JSON
}
`, r.template(data), r.integrationRuntime(), data.RandomInteger)
}

func (r DataFactoryLinkedCustomServiceResource) integrationRuntime() string {
	return `
resource "azurerm_data_factory_integration_runtime_azure_ssis" "test" {
  name            = "managed-integration-runtime"
  data_factory_id = azurerm_data_factory.test.id
  location        = azurerm_resource_group.test.location
  node_size       = "Standard_D8_v3"
}
`
}

func (r DataFactoryLinkedCustomServiceResource) web(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-df-%d"
  location = "%s"
}

resource "azurerm_data_factory" "test" {
  name                = "acctestdf%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "Web"
  type_properties_json = <<JSON
{
  "authenticationType": "Anonymous",
  "url": "http://www.bing.com"
}
JSON
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r DataFactoryLinkedCustomServiceResource) search(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-df-%d"
  location = "%s"
}

resource "azurerm_data_factory" "test" {
  name                = "acctestdf%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_search_service" "test" {
  name                = "acctestsearchservice%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  sku                 = "standard"
}

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "AzureSearch"
  type_properties_json = <<JSON
{
  "url": "https://${azurerm_search_service.test.name}.search.windows.net",
  "key": {
    "type": "SecureString",
    "value": "${azurerm_search_service.test.primary_key}"
  }
}
JSON
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (r DataFactoryLinkedCustomServiceResource) fileStorage(data acceptance.TestData, share string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_data_factory_linked_custom_service" "test" {
  name                 = "acctestls%d"
  data_factory_id      = azurerm_data_factory.test.id
  type                 = "AzureFileStorage"
  type_properties_json = <<JSON
{
  "connectionString": "${azurerm_storage_account.test.primary_connection_string}",
  "serviceEndpoint": "${azurerm_storage_account.test.primary_file_endpoint}",
  "fileShare": "%s"
}
JSON
}
`, r.template(data), data.RandomInteger, share)
}

func (r DataFactoryLinkedCustomServiceResource) checkTypeProperty(name string) func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		id, err := linkedservices.ParseLinkedServiceID(state.ID)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
		defer cancel()
		resp, err := datafactoryclient.From(clients).LinkedServicesClient.Get(ctx, *id, linkedservices.DefaultGetOperationOptions())
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}

		var payload struct {
			Properties struct {
				TypeProperties map[string]interface{} `json:"typeProperties"`
			} `json:"properties"`
		}
		if err := json.NewDecoder(resp.HttpResponse.Body).Decode(&payload); err != nil {
			return fmt.Errorf("decoding %s: %+v", id, err)
		}

		var expectedTypeProperties map[string]interface{}
		if err := json.Unmarshal([]byte(state.Attributes["type_properties_json"]), &expectedTypeProperties); err != nil {
			return fmt.Errorf("decoding configured type properties for %s: %+v", id, err)
		}

		expectedValue, ok := expectedTypeProperties[name]
		if !ok {
			return fmt.Errorf("expected `%s` to be configured on %s", name, id)
		}

		actualValue, ok := payload.Properties.TypeProperties[name]
		if !ok {
			return fmt.Errorf("expected `%s` to be persisted on %s", name, id)
		}

		if !reflect.DeepEqual(actualValue, expectedValue) {
			return fmt.Errorf("expected `%s` on %s to be `%v`, got `%v`", name, id, expectedValue, actualValue)
		}

		return nil
	}
}

func (DataFactoryLinkedCustomServiceResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-df-%d"
  location = "%s"
}

resource "azurerm_data_factory" "test" {
  name                = "acctestdf%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomString)
}
