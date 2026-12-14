// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

// TestAccDataFactoryLinkedServiceAzureSQLDatabase_V0ToV1_5150 tests the state migration of the `id` from the lowercased
// `linkedservices` segment to the canonical `linkedServices` segment used by `hashicorp/go-azure-sdk`.
// It uses v5.15.0 as the setup version because it is the last release where the `id` was set into state with the lowercased `linkedservices` segment.
func TestAccDataFactoryLinkedServiceAzureSQLDatabase_V0ToV1_5150(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_data_factory_linked_service_azure_sql_database", "test")
	r := DataFactoryLinkedServiceAzureSqlDatabaseResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("id").HasValue(fmt.Sprintf("/subscriptions/%[1]s/resourceGroups/acctestRG-df-%[2]d/providers/Microsoft.DataFactory/factories/acctestdf%[2]d/linkedservices/acctestlssql%[2]d", data.Subscriptions.Primary, data.RandomInteger)),
			),
		},
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("id").HasValue(fmt.Sprintf("/subscriptions/%[1]s/resourceGroups/acctestRG-df-%[2]d/providers/Microsoft.DataFactory/factories/acctestdf%[2]d/linkedServices/acctestlssql%[2]d", data.Subscriptions.Primary, data.RandomInteger)),
			),
		},
	}, "5.15.0")
}
