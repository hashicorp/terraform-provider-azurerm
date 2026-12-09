// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_execute_job_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

type MsSqlExecuteJobAction struct{}

func TestAccMsSqlExecuteJobAction_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_execute_job", "test")
	a := MsSqlExecuteJobAction{}

	acceptance.ParallelTest(t, resource.TestCase{
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: a.basic(data),
				Check:  nil, // TODO
			},
		},
	})
}

func TestAccMsSqlExecuteJobAction_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_mssql_execute_job", "test")
	a := MsSqlExecuteJobAction{}

	acceptance.ParallelTest(t, resource.TestCase{
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: a.complete(data),
				Check:  nil, // TODO
			},
		},
	})
}

func (r *MsSqlExecuteJobAction) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

action "azurerm_mssql_execute_job" "test" {
  config {
    job_id = azurerm_mssql_job.test.id
  }
}
`, r.template(data))
}

func (r *MsSqlExecuteJobAction) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

action "azurerm_mssql_execute_job" "test" {
  config {
    job_id              = azurerm_mssql_job.test.id
    wait_for_completion = true
    timeout             = "5m"
  }
}
`, r.template(data))
}

func (r *MsSqlExecuteJobAction) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "terraform_data" "trigger" {
  input = azurerm_mssql_job_step.test.id
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.azurerm_mssql_execute_job.test]
    }
  }
}
`, MsSqlExecuteJobAction{}.msSqlJobStepTestBasic(data))
}

func (r MsSqlExecuteJobAction) msSqlJobStepTestBasic(data acceptance.TestData) string {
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
`, r.msSqlJobStepTestTemplate(data), data.RandomInteger)
}

func (r MsSqlExecuteJobAction) msSqlJobStepTestTemplate(data acceptance.TestData) string {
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
