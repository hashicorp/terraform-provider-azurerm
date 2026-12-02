// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link_test

import (
	"context"
	"fmt"
	"os"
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

// A Managed Instance Link (Distributed Availability Group) requires an existing SQL Server availability group with a
// database mirroring endpoint and a certificate trust configured between SQL Server and the Managed Instance.
// This can't be provisioned with this provider, so these tests need pre-provisioned infrastructure supplied via the
// following environment variables.
const (
	envManagedInstanceId            = "ARM_TEST_MSSQL_MI_LINK_MANAGED_INSTANCE_ID"
	envPartnerEndpoint              = "ARM_TEST_MSSQL_MI_LINK_PARTNER_ENDPOINT"
	envPartnerAvailabilityGroupName = "ARM_TEST_MSSQL_MI_LINK_PARTNER_AVAILABILITY_GROUP_NAME"
	envDatabaseName                 = "ARM_TEST_MSSQL_MI_LINK_DATABASE_NAME"
)

type MssqlManagedInstanceLinkResource struct{}

// The tests share the same SQL Server availability group, which can only participate in a single link at a time,
// so they must be run sequentially.
func TestAccMssqlManagedInstanceLink_sequential(t *testing.T) {
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"link": {
			"basic":            testAccMssqlManagedInstanceLink_basic,
			"requiresImport":   testAccMssqlManagedInstanceLink_requiresImport,
			"complete":         testAccMssqlManagedInstanceLink_complete,
			"update":           testAccMssqlManagedInstanceLink_update,
			"list":             testAccMssqlManagedInstanceLink_list,
			"resourceIdentity": testAccMssqlManagedInstanceLink_resourceIdentity,
		},
	})
}

func testAccMssqlManagedInstanceLink_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}
	r.preCheck(t)

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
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

func testAccMssqlManagedInstanceLink_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}
	r.preCheck(t)

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func testAccMssqlManagedInstanceLink_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}
	r.preCheck(t)

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccMssqlManagedInstanceLink_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_link", "test")
	r := MssqlManagedInstanceLinkResource{}
	r.preCheck(t)

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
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

func (MssqlManagedInstanceLinkResource) preCheck(t *testing.T) {
	for _, v := range []string{envManagedInstanceId, envPartnerEndpoint, envPartnerAvailabilityGroupName, envDatabaseName} {
		if os.Getenv(v) == "" {
			t.Skipf("`%s` must be set for acceptance tests!", v)
		}
	}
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

func (MssqlManagedInstanceLinkResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_mssql_managed_instance_link" "test" {
  name                             = "acctest-link-%[1]d"
  managed_instance_id              = "%[2]s"
  database_names                   = ["%[3]s"]
  instance_availability_group_name = "acctest-miag-%[1]d"
  partner_availability_group_name  = "%[4]s"
  partner_endpoint                 = "%[5]s"
}
`, data.RandomInteger, os.Getenv(envManagedInstanceId), os.Getenv(envDatabaseName), os.Getenv(envPartnerAvailabilityGroupName), os.Getenv(envPartnerEndpoint))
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

func (MssqlManagedInstanceLinkResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_mssql_managed_instance_link" "test" {
  name                             = "acctest-link-%[1]d"
  managed_instance_id              = "%[2]s"
  database_names                   = ["%[3]s"]
  instance_availability_group_name = "acctest-miag-%[1]d"
  partner_availability_group_name  = "%[4]s"
  partner_endpoint                 = "%[5]s"
  failover_mode                    = "None"
  instance_link_role               = "Secondary"
  replication_mode                 = "Sync"
  seeding_mode                     = "Automatic"
}
`, data.RandomInteger, os.Getenv(envManagedInstanceId), os.Getenv(envDatabaseName), os.Getenv(envPartnerAvailabilityGroupName), os.Getenv(envPartnerEndpoint))
}
