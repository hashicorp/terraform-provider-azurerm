// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func TestAccKubernetesManagedNamespace_listByKubernetesClusterID(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_managed_namespace", "list")
	r := KubernetesManagedNamespaceResource{}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: framework.ProtoV5ProviderFactoriesInit(context.Background(), "azurerm"),
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
			},
			{
				Query:  true,
				Config: r.basicQuery(),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLengthAtLeast("azurerm_kubernetes_managed_namespace.list", 1),
					querycheck.ExpectIdentity(
						"azurerm_kubernetes_managed_namespace.list",
						map[string]knownvalue.Check{
							"name":                 knownvalue.StringExact(fmt.Sprintf("acctestns%d", data.RandomInteger)),
							"resource_group_name":  knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"managed_cluster_name": knownvalue.StringRegexp(regexp.MustCompile(strconv.Itoa(data.RandomInteger))),
							"subscription_id":      knownvalue.StringExact(data.Subscriptions.Primary),
						},
					),
				},
			},
		},
	})
}

func (r KubernetesManagedNamespaceResource) basicQuery() string {
	return `
list "azurerm_kubernetes_managed_namespace" "list" {
  provider = azurerm
  config {
    kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  }
}
`
}
