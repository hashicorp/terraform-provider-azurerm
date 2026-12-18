// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventhub/2024-01-01/eventhubs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	eventhubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type EventhubResource struct{}

func TestEventHub_partitionCountValidation(t *testing.T) {
	cases := []struct {
		Value    int
		ErrCount int
	}{
		{
			Value:    0,
			ErrCount: 1,
		},
		{
			Value:    1,
			ErrCount: 0,
		},
		{
			Value:    2,
			ErrCount: 0,
		},
		{
			Value:    3,
			ErrCount: 0,
		},
		{
			Value:    21,
			ErrCount: 0,
		},
		{
			Value:    1024,
			ErrCount: 0,
		},
		{
			Value:    1025,
			ErrCount: 1,
		},
	}

	for _, tc := range cases {
		_, errors := validate.ValidateEventHubPartitionCount(tc.Value, "azurerm_eventhub")

		if len(errors) != tc.ErrCount {
			t.Fatalf("Expected the Azure RM EventHub Partition Count to trigger a validation error")
		}
	}
}

func TestEventHub_messageRetentionCountValidation(t *testing.T) {
	cases := []struct {
		Value    int
		ErrCount int
	}{
		{
			Value:    0,
			ErrCount: 1,
		}, {
			Value:    1,
			ErrCount: 0,
		}, {
			Value:    2,
			ErrCount: 0,
		}, {
			Value:    3,
			ErrCount: 0,
		}, {
			Value:    4,
			ErrCount: 0,
		}, {
			Value:    5,
			ErrCount: 0,
		}, {
			Value:    6,
			ErrCount: 0,
		}, {
			Value:    90,
			ErrCount: 0,
		}, {
			Value:    91,
			ErrCount: 1,
		},
	}

	for _, tc := range cases {
		_, errors := validate.ValidateEventHubMessageRetentionCount(tc.Value, "azurerm_eventhub")

		if len(errors) != tc.ErrCount {
			t.Fatalf("Expected the Azure RM EventHub Message Retention Count to trigger a validation error")
		}
	}
}

func TestEventHub_archiveNameFormatValidation(t *testing.T) {
	cases := []struct {
		Value    string
		ErrCount int
	}{
		{
			Value:    "",
			ErrCount: 9,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 0,
		},
		{
			Value:    "Prod_{Eventub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Month}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}/{Day}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Hour}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Minute}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Second}",
			ErrCount: 1,
		},
		{
			Value:    "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}",
			ErrCount: 1,
		},
	}

	for _, tc := range cases {
		_, errors := validate.ValidateEventHubArchiveNameFormat(tc.Value, "azurerm_eventhub")

		if len(errors) != tc.ErrCount {
			t.Fatalf("Expected %q to trigger a validation error", tc.Value)
		}
	}
}

func TestAccEventHub_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, 2),
		},
	}, "")
}

func TestAccEventHub_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_basicOnePartition(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partition_count").HasValue("1"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_eventhub"),
		},
	})
}

func TestAccEventHub_partitionCountUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.partitionCount(data, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partition_count").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.partitionCount(data, 10),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partition_count").HasValue("10"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_dedicatedClusterPartitionCountUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.dedicatedClusterStandard(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partition_count").HasValue("2"),
			),
		},
		data.ImportStep(),
		{
			Config: r.dedicatedClusterStandardPartitionCountUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("partition_count").HasValue("10"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_standard(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.standard(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_retentionDescriptionWithDeleteCleanupPolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.retentionDescriptionWithDeleteCleanupPolicy(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_retentionDescriptionWithCompactCleanupPolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.retentionDescriptionWithCompactCleanupPolicy(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_retentionDescriptionUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.retentionDescriptionWithDeleteCleanupPolicy(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.retentionDescriptionUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescription(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("true"),
				check.That(data.ResourceName).Key("capture_description.0.skip_empty_archives").HasValue("true"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionSystemIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescriptionUsingSystemAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("true"),
				check.That(data.ResourceName).Key("capture_description.0.skip_empty_archives").HasValue("true"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionUserAssignIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescriptionUsingUserAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionUserAssignIdentityError(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.captureDescriptionUsingUserAssignedIdentityError(data, true),
			ExpectError: regexp.MustCompile("`storage_authentication_id` must be specified when `storage_authentication_type` is set to `UserAssigned`"),
		},
	})
}

func TestAccEventHub_captureDescriptionIdentityUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescriptionUsingSystemAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescriptionUsingUserAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionManagedIdentityUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescriptionUsingUserAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionDisabled(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescription(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("true"),
			),
		},
		data.ImportStep(),
		{
			Config: r.captureDescription(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("false"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_captureDescriptionUpdateDestinationStorage(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.captureDescriptionUsingSystemAssignedIdentity(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("true"),
			),
		},
		{
			Config: r.captureDescriptionUpdateDestinationStorage(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("false"),
			),
		},
		{
			Config: r.captureDescriptionUsingSystemAssignedIdentity(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("capture_description.0.enabled").HasValue("false"),
			),
		},
	})
}

func TestAccEventHub_messageRetentionUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.standard(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("message_retention").HasValue("7"),
			),
		},
		data.ImportStep(),
		{
			Config: r.messageRetentionUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("message_retention").HasValue("5"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccEventHub_eventhubStatus(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_eventhub", "test")
	r := EventhubResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.eventhubStatus(data, "Active"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.eventhubStatus(data, "Disabled"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (EventhubResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := eventhubs.ParseEventhubID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := eventhubclient.From(clients).EventHubsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (EventhubResource) basic(data acceptance.TestData, partitionCount int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctesteventhubnamespace-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Basic"
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteventhub-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = %d
  message_retention = 1
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, partitionCount)
}

func (EventhubResource) requiresImport(data acceptance.TestData) string {
	template := EventhubResource{}.basic(data, 2)
	return fmt.Sprintf(`
%s

resource "azurerm_eventhub" "import" {
  name              = azurerm_eventhub.test.name
  namespace_id      = azurerm_eventhub.test.namespace_id
  partition_count   = azurerm_eventhub.test.partition_count
  message_retention = azurerm_eventhub.test.message_retention
}
`, template)
}

func (EventhubResource) partitionCount(data acceptance.TestData, partitionCount int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctesteventhubnamespace-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Premium"
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteventhub-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = %d
  message_retention = 1
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, partitionCount)
}

func (EventhubResource) standard(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctest-EHN-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}

resource "azurerm_eventhub" "test" {
  name              = "acctest-EH-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 7
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) dedicatedClusterStandardPartitionCountUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_cluster" "test" {
  name                = "acctest-EHC-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Dedicated_1"
}

resource "azurerm_eventhub_namespace" "test" {
  name                 = "acctest-EHN-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  sku                  = "Standard"
  dedicated_cluster_id = azurerm_eventhub_cluster.test.id
}

resource "azurerm_eventhub" "test" {
  name              = "acctest-EH-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 10
  message_retention = 1
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) dedicatedClusterStandard(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_cluster" "test" {
  name                = "acctest-EHC-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Dedicated_1"
}

resource "azurerm_eventhub_namespace" "test" {
  name                 = "acctest-EHN-%d"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  sku                  = "Standard"
  dedicated_cluster_id = azurerm_eventhub_cluster.test.id
}

resource "azurerm_eventhub" "test" {
  name              = "acctest-EH-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 7
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, data.RandomInteger)
}

func (r EventhubResource) captureDescription(data acceptance.TestData, enabled bool) string {
	enabledString := strconv.FormatBool(enabled)
	return fmt.Sprintf(`
%s
resource "azurerm_eventhub_namespace" "test" {
  name                = "acctestehn%s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteh%s"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 7

  capture_description {
    enabled             = %s
    encoding            = "Avro"
    interval_in_seconds = 60
    size_limit_in_bytes = 10485760
    skip_empty_archives = true

    destination {
      name                = "EventHubArchive.AzureBlockBlob"
      archive_name_format = "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}"
      blob_container_name = azurerm_storage_container.test.name
      storage_account_id  = azurerm_storage_account.test.id
    }
  }
}
`, r.template(data), data.RandomString, data.RandomString, enabledString)
}

func (r EventhubResource) captureDescriptionUsingSystemAssignedIdentity(data acceptance.TestData, enabled bool) string {
	enabledString := strconv.FormatBool(enabled)
	return fmt.Sprintf(`
%s
resource "azurerm_eventhub_namespace" "test" {
  name                = "acctestehn%s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "saContributorRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "saOwnerRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Owner"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_eventhub" "test" {
  name            = "acctesteh%s"
  namespace_id    = azurerm_eventhub_namespace.test.id
  partition_count = 2

  retention_description {
    cleanup_policy                    = "Compact"
    tombstone_retention_time_in_hours = 7
  }

  capture_description {
    enabled             = %s
    encoding            = "Avro"
    interval_in_seconds = 60
    size_limit_in_bytes = 10485760
    skip_empty_archives = true

    destination {
      name                        = "EventHubArchive.AzureBlockBlob"
      archive_name_format         = "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}"
      blob_container_name         = azurerm_storage_container.test.name
      storage_account_id          = azurerm_storage_account.test.id
      storage_authentication_type = "SystemAssigned"
    }
  }
  depends_on = [azurerm_role_assignment.saContributorRoleAssignment, azurerm_role_assignment.saOwnerRoleAssignment]
}
`, r.template(data), data.RandomString, data.RandomString, enabledString)
}

func (r EventhubResource) captureDescriptionUsingUserAssignedIdentity(data acceptance.TestData, enabled bool) string {
	enabledString := strconv.FormatBool(enabled)
	return fmt.Sprintf(`
%s

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctestehn%s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }
}

resource "azurerm_role_assignment" "saContributorRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_role_assignment" "saOwnerRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Owner"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteh%s"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 7

  capture_description {
    enabled             = %s
    encoding            = "Avro"
    interval_in_seconds = 60
    size_limit_in_bytes = 10485760
    skip_empty_archives = true

    destination {
      name                        = "EventHubArchive.AzureBlockBlob"
      archive_name_format         = "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}"
      blob_container_name         = azurerm_storage_container.test.name
      storage_account_id          = azurerm_storage_account.test.id
      storage_authentication_type = "UserAssigned"
      storage_authentication_id   = azurerm_user_assigned_identity.test.id
    }
  }
  depends_on = [azurerm_eventhub_namespace.test, azurerm_role_assignment.saContributorRoleAssignment, azurerm_role_assignment.saOwnerRoleAssignment]
}
`, r.template(data), data.RandomString, data.RandomString, enabledString)
}

func (r EventhubResource) captureDescriptionUsingUserAssignedIdentityError(data acceptance.TestData, enabled bool) string {
	enabledString := strconv.FormatBool(enabled)
	return fmt.Sprintf(`
%s

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctestehn%s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }
}

resource "azurerm_role_assignment" "saContributorRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_role_assignment" "saOwnerRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Owner"
  principal_id         = azurerm_user_assigned_identity.test.principal_id
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteh%s"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 7

  capture_description {
    enabled             = %s
    encoding            = "Avro"
    interval_in_seconds = 60
    size_limit_in_bytes = 10485760
    skip_empty_archives = true

    destination {
      name                        = "EventHubArchive.AzureBlockBlob"
      archive_name_format         = "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}"
      blob_container_name         = azurerm_storage_container.test.name
      storage_account_id          = azurerm_storage_account.test.id
      storage_authentication_type = "UserAssigned"
    }
  }
  depends_on = [azurerm_eventhub_namespace.test, azurerm_role_assignment.saContributorRoleAssignment, azurerm_role_assignment.saOwnerRoleAssignment]
}
`, r.template(data), data.RandomString, data.RandomString, enabledString)
}

func (r EventhubResource) captureDescriptionUpdateDestinationStorage(data acceptance.TestData, enabled bool) string {
	enabledString := strconv.FormatBool(enabled)
	return fmt.Sprintf(`
%s

resource "azurerm_storage_account" "second" {
  name                     = "accsecondtestsa%s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "second" {
  name                  = "accsecondtest%s"
  storage_account_id    = azurerm_storage_account.second.id
  container_access_type = "private"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctestehn%s"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_role_assignment" "saContributorRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "saOwnerRoleAssignment" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Owner"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "saContributorRoleAssignment-second" {
  scope                = azurerm_storage_account.second.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_role_assignment" "saOwnerRoleAssignment-second" {
  scope                = azurerm_storage_account.second.id
  role_definition_name = "Storage Blob Data Owner"
  principal_id         = azurerm_eventhub_namespace.test.identity[0].principal_id
}

resource "azurerm_eventhub" "test" {
  name            = "acctesteh%s"
  namespace_id    = azurerm_eventhub_namespace.test.id
  partition_count = 2

  retention_description {
    cleanup_policy                    = "Compact"
    tombstone_retention_time_in_hours = 7
  }

  capture_description {
    enabled             = %s
    encoding            = "Avro"
    interval_in_seconds = 60
    size_limit_in_bytes = 10485760
    skip_empty_archives = true

    destination {
      name                        = "EventHubArchive.AzureBlockBlob"
      archive_name_format         = "Prod_{EventHub}/{Namespace}\\{PartitionId}_{Year}_{Month}/{Day}/{Hour}/{Minute}/{Second}"
      blob_container_name         = azurerm_storage_container.second.name
      storage_account_id          = azurerm_storage_account.second.id
      storage_authentication_type = "SystemAssigned"
    }
  }
  depends_on = [azurerm_role_assignment.saContributorRoleAssignment, azurerm_role_assignment.saOwnerRoleAssignment, azurerm_role_assignment.saContributorRoleAssignment-second, azurerm_role_assignment.saOwnerRoleAssignment-second]
}
`, r.template(data), data.RandomString, data.RandomString, data.RandomString, data.RandomString, enabledString)
}

func (EventhubResource) retentionDescriptionWithDeleteCleanupPolicy(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctest-EHN-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}

resource "azurerm_eventhub" "test" {
  name            = "acctest-EH-%d"
  namespace_id    = azurerm_eventhub_namespace.test.id
  partition_count = 2
  retention_description {
    cleanup_policy          = "Delete"
    retention_time_in_hours = 7
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) retentionDescriptionWithCompactCleanupPolicy(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctest-EHN-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}

resource "azurerm_eventhub" "test" {
  name            = "acctest-EH-%d"
  namespace_id    = azurerm_eventhub_namespace.test.id
  partition_count = 2
  retention_description {
    cleanup_policy                    = "Compact"
    tombstone_retention_time_in_hours = 7
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) retentionDescriptionUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctest-EHN-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}

resource "azurerm_eventhub" "test" {
  name            = "acctest-EH-%d"
  namespace_id    = azurerm_eventhub_namespace.test.id
  partition_count = 2
  retention_description {
    cleanup_policy          = "Delete"
    retention_time_in_hours = 9
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) messageRetentionUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctest-EHN-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}

resource "azurerm_eventhub" "test" {
  name              = "acctest-EH-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 2
  message_retention = 5
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (EventhubResource) eventhubStatus(data acceptance.TestData, status string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_eventhub_namespace" "test" {
  name                = "acctesteventhubnamespace-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Basic"
}

resource "azurerm_eventhub" "test" {
  name              = "acctesteventhub-%d"
  namespace_id      = azurerm_eventhub_namespace.test.id
  partition_count   = 5
  message_retention = 1
  status            = "%s"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger, status)
}

func (r EventhubResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-eventhub-%d"
  location = "%s"
}

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctest-uai1-%d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
}

resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

resource "azurerm_storage_container" "test" {
  name                  = "acctest%s"
  storage_account_id    = azurerm_storage_account.test.id
  container_access_type = "private"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomString, data.RandomString)
}
