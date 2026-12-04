// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kusto_attached_database_configuration_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/kusto/2024-04-13/attacheddatabaseconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	kustoclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/kusto/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KustoAttachedDatabaseConfigurationResource struct{}

func TestAccKustoAttachedDatabaseConfiguration_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kusto_attached_database_configuration", "test")
	r := KustoAttachedDatabaseConfigurationResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccKustoAttachedDatabaseConfiguration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kusto_attached_database_configuration", "test")
	r := KustoAttachedDatabaseConfigurationResource{}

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

func TestAccKustoAttachedDatabaseConfiguration_databaseNameOverride(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kusto_attached_database_configuration", "test")
	r := KustoAttachedDatabaseConfigurationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.databaseNameOverride(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKustoAttachedDatabaseConfiguration_databaseNamePrefix(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kusto_attached_database_configuration", "test")
	r := KustoAttachedDatabaseConfigurationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.databaseNamePrefix(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccKustoAttachedDatabaseConfiguration_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kusto_attached_database_configuration", "test")
	r := KustoAttachedDatabaseConfigurationResource{}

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

func (KustoAttachedDatabaseConfigurationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := attacheddatabaseconfigurations.ParseAttachedDatabaseConfigurationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := kustoclient.From(clients).AttachedDatabaseConfigurationsClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %v", id.String(), err)
	}

	if resp.Model == nil {
		return nil, errors.New("response model is empty")
	}

	return pointer.To(resp.Model.Properties != nil), nil
}

func (r KustoAttachedDatabaseConfigurationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kusto_attached_database_configuration" "test" {
  name                = "acctestka-%d"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  cluster_name        = azurerm_kusto_cluster.cluster1.name
  cluster_id          = azurerm_kusto_cluster.cluster2.id
  database_name       = azurerm_kusto_database.test.name

  sharing {
    external_tables_to_exclude    = ["ExternalTable2"]
    external_tables_to_include    = ["ExternalTable1"]
    functions_to_exclude          = ["Function2"]
    functions_to_include          = ["Function1"]
    materialized_views_to_exclude = ["MaterializedViewTable2"]
    materialized_views_to_include = ["MaterializedViewTable1"]
    tables_to_exclude             = ["Table2"]
    tables_to_include             = ["Table1"]
  }
}
`, r.template(data), data.RandomInteger)
}

func (r KustoAttachedDatabaseConfigurationResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kusto_attached_database_configuration" "test" {
  name                = "acctestka-%d"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  cluster_name        = azurerm_kusto_cluster.cluster1.name
  cluster_id          = azurerm_kusto_cluster.cluster2.id
  database_name       = azurerm_kusto_database.test.name

  sharing {
    external_tables_to_exclude    = ["ExternalTable3", "ExternalTable4"]
    external_tables_to_include    = ["ExternalTable1", "ExternalTable2"]
    functions_to_exclude          = ["Function3", "Function4"]
    functions_to_include          = ["Function1", "Function2"]
    materialized_views_to_exclude = ["MaterializedViewTable3", "MaterializedViewTable4"]
    materialized_views_to_include = ["MaterializedViewTable1", "MaterializedViewTable2"]
    tables_to_exclude             = ["Table3", "Table4"]
    tables_to_include             = ["Table1", "Table2"]
  }
}
`, r.template(data), data.RandomInteger)
}

func (r KustoAttachedDatabaseConfigurationResource) databaseNameOverride(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kusto_attached_database_configuration" "test" {
  name                   = "acctestka-%d"
  resource_group_name    = azurerm_resource_group.rg.name
  location               = azurerm_resource_group.rg.location
  cluster_name           = azurerm_kusto_cluster.cluster1.name
  cluster_id             = azurerm_kusto_cluster.cluster2.id
  database_name          = azurerm_kusto_database.test.name
  database_name_override = "overridden-database-name"
}
`, r.template(data), data.RandomInteger)
}

func (r KustoAttachedDatabaseConfigurationResource) databaseNamePrefix(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_kusto_attached_database_configuration" "test" {
  name                 = "acctestka-%d"
  resource_group_name  = azurerm_resource_group.rg.name
  location             = azurerm_resource_group.rg.location
  cluster_name         = azurerm_kusto_cluster.cluster1.name
  cluster_id           = azurerm_kusto_cluster.cluster2.id
  database_name        = "*"
  database_name_prefix = "prefix-"
}
`, r.template(data), data.RandomInteger)
}

func (KustoAttachedDatabaseConfigurationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "rg" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_kusto_cluster" "cluster1" {
  name                = "acctestkc1%s"
  location            = azurerm_resource_group.rg.location
  resource_group_name = azurerm_resource_group.rg.name

  sku {
    name     = "Dev(No SLA)_Standard_D11_v2"
    capacity = 1
  }
}

resource "azurerm_kusto_cluster" "cluster2" {
  name                = "acctestkc2%s"
  location            = azurerm_resource_group.rg.location
  resource_group_name = azurerm_resource_group.rg.name

  sku {
    name     = "Dev(No SLA)_Standard_D11_v2"
    capacity = 1
  }
}

resource "azurerm_kusto_database" "followed_database" {
  name                = "acctestkd-%d"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  cluster_name        = azurerm_kusto_cluster.cluster1.name
}

resource "azurerm_kusto_database" "test" {
  name                = "acctestkd2-%d"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  cluster_name        = azurerm_kusto_cluster.cluster2.name
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString, data.RandomInteger, data.RandomInteger)
}
