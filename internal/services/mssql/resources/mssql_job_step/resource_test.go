// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_job_step_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/jobsteps"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MssqlJobStepResource struct{}

func TestAccMsSqlJobStep_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MsSqlJobStepTestResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccMsSqlJobStep_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MssqlJobStepResource{}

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

func TestAccMsSqlJobStep_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MssqlJobStepResource{}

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

func TestAccMsSqlJobStep_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MssqlJobStepResource{}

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
	})
}

func TestAccMsSqlJobStep_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MssqlJobStepResource{}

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

func TestAccMsSqlJobStep_removeCredentialExpectReplace(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_job_step", "test")
	r := MssqlJobStepResource{}

	// Ignoring recreation of the resource as we're purposely testing that the `CustomizeDiff`
	// forces a new resource to be created when removing the `job_credential_id` property.
	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("job_credential_id").IsSet(),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(data),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("job_credential_id").HasValue(""),
			),
		},
		data.ImportStep(),
	})
}

func (MssqlJobStepResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := jobsteps.ParseStepID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := mssqlclient.From(client).JobStepsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r MssqlJobStepResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_job_step" "test" {
  name                = "acctest-job-step-%[2]d"
  job_id              = azurerm_mssql_job.test.id
  job_target_group_id = azurerm_mssql_job_target_group.test.id

  job_step_index = 1
  sql_script     = <<EOT
IF NOT EXISTS (SELECT * FROM sys.objects WHERE [name] = N'Person')
  CREATE TABLE Person (
    FirstName NVARCHAR(50),
    LastName NVARCHAR(50),
  );
EOT
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlJobStepResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_job_step" "import" {
  name                = azurerm_mssql_job_step.test.name
  job_id              = azurerm_mssql_job.test.id
  job_target_group_id = azurerm_mssql_job_target_group.test.id

  job_step_index = 1
  sql_script     = <<EOT
IF NOT EXISTS (SELECT * FROM sys.objects WHERE [name] = N'Person')
  CREATE TABLE Person (
    FirstName NVARCHAR(50),
    LastName NVARCHAR(50),
  );
EOT
}
`, r.basic(data))
}

func (r MssqlJobStepResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_mssql_job_step" "test" {
  name                = "acctest-job-step-%[2]d"
  job_id              = azurerm_mssql_job.test.id
  job_credential_id   = azurerm_mssql_job_credential.test.id
  job_target_group_id = azurerm_mssql_job_target_group.test.id

  job_step_index = 1
  sql_script     = <<EOT
IF NOT EXISTS (SELECT * FROM sys.objects WHERE [name] = N'Pets')
  CREATE TABLE Pets (
    Animal NVARCHAR(50),
    Name NVARCHAR(50),
  );
EOT

  initial_retry_interval_seconds    = 1
  maximum_retry_interval_seconds    = 2
  retry_attempts                    = 3
  retry_interval_backoff_multiplier = 4.5
  timeout_seconds                   = 12345

  output_target {
    job_credential_id = azurerm_mssql_job_credential.test.id
    mssql_database_id = azurerm_mssql_database.test.id
    table_name        = "test"
    schema_name       = "dbo"
  }
}
`, r.template(data), data.RandomInteger)
}

func (r MssqlJobStepResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_mssql_server" "test" {
  name                         = "acctest-server-%[1]d"
  location                     = azurerm_resource_group.test.location
  resource_group_name          = azurerm_resource_group.test.name
  version                      = "12.0"
  administrator_login          = "4dm1n157r470r"
  administrator_login_password = "4-v3ry-53cr37-p455w0rd"
}

resource "azurerm_mssql_database" "test" {
  name      = "acctest-db-%[1]d"
  server_id = azurerm_mssql_server.test.id
  collation = "SQL_Latin1_General_CP1_CI_AS"
  sku_name  = "S1"
}

resource "azurerm_user_assigned_identity" "test" {
  name                = "acctest-identity-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_mssql_job_agent" "test" {
  name        = "acctest-job-agent-%[1]d"
  location    = azurerm_resource_group.test.location
  database_id = azurerm_mssql_database.test.id

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.test.id]
  }
}

resource "azurerm_mssql_job" "test" {
  name         = "acctest-job-%[1]d"
  job_agent_id = azurerm_mssql_job_agent.test.id
}

resource "azurerm_mssql_job_target_group" "test" {
  name         = "acctest-target-group-%[1]d"
  job_agent_id = azurerm_mssql_job_agent.test.id
}

resource "azurerm_mssql_job_credential" "test" {
  name         = "acctest-job-credential-%[1]d"
  job_agent_id = azurerm_mssql_job_agent.test.id
  username     = "testusername"
  password     = "testpassword"
}
`, data.RandomInteger, data.Locations.Primary)
}
