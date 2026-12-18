// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group_test

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccMssqlManagedInstanceServerTrustGroup_list_basic(t *testing.T) {
	r := MssqlManagedInstanceServerTrustGroupResource{}
	listResourceAddress := "azurerm_mssql_managed_instance_server_trust_group.list"

	data := acceptance.BuildTestData(t, "azurerm_mssql_managed_instance_server_trust_group", "test")

	resource.Test(t, resource.TestCase{
		PreCheck: func() { acceptance.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "=0.13.1",
				Source:            "registry.terraform.io/hashicorp/time",
			},
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
			},
			{
				Query:  true,
				Config: r.basicQueryByLocation(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listResourceAddress, 1),
					querycheck.ExpectIdentity(
						listResourceAddress,
						map[string]knownvalue.Check{
							"name":                knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"resource_group_name": knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"location_name":       knownvalue.StringExact(location.Normalize(data.Locations.Primary)),
							"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
						},
					),
				},
			},
			{
				Query:  true,
				Config: r.basicQueryByManagedInstance(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listResourceAddress, 1),
					querycheck.ExpectIdentity(
						listResourceAddress,
						map[string]knownvalue.Check{
							"name":                knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"resource_group_name": knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"location_name":       knownvalue.StringExact(location.Normalize(data.Locations.Primary)),
							"subscription_id":     knownvalue.StringExact(data.Subscriptions.Primary),
						},
					),
				},
			},
		},
	})
}

func (MssqlManagedInstanceServerTrustGroupResource) basicQueryByLocation() string {
	return `
list "azurerm_mssql_managed_instance_server_trust_group" "list" {
  provider = azurerm
  config {
    resource_group_name = azurerm_resource_group.test.name
    location            = azurerm_resource_group.test.location
  }
}
`
}

func (MssqlManagedInstanceServerTrustGroupResource) basicQueryByManagedInstance() string {
	return `
list "azurerm_mssql_managed_instance_server_trust_group" "list" {
  provider = azurerm
  config {
    managed_instance_id = azurerm_mssql_managed_instance.first.id
  }
}
`
}
