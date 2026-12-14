// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0
package kubernetes_managed_namespace_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

type KubernetesManagedNamespaceDataSource struct{}

func TestAccKubernetesManagedNamespaceDataSource_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_kubernetes_managed_namespace", "test")
	r := KubernetesManagedNamespaceDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("adoption_policy").HasValue("Never"),
				check.That(data.ResourceName).Key("annotations.purpose").HasValue("acctest"),
				check.That(data.ResourceName).Key("delete_policy").HasValue("Delete"),
				check.That(data.ResourceName).Key("location").HasValue(location.Normalize(data.Locations.Primary)),
				check.That(data.ResourceName).Key("network_policy.0.egress").HasValue("AllowAll"),
				check.That(data.ResourceName).Key("network_policy.0.ingress").HasValue("AllowSameNamespace"),
				check.That(data.ResourceName).Key("resource_quota.0.cpu_request").HasValue("1000m"),
				check.That(data.ResourceName).Key("resource_quota.0.cpu_limit").HasValue("2000m"),
				check.That(data.ResourceName).Key("resource_quota.0.memory_request").HasValue("1Gi"),
				check.That(data.ResourceName).Key("resource_quota.0.memory_limit").HasValue("2Gi"),
				check.That(data.ResourceName).Key("tags.environment").HasValue("test"),
			),
		},
	})
}

func TestAccKubernetesManagedNamespaceDataSource_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_kubernetes_managed_namespace", "test")
	r := KubernetesManagedNamespaceDataSource{}

	data.DataSourceRegressionTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func (KubernetesManagedNamespaceDataSource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

data "azurerm_kubernetes_managed_namespace" "test" {
  name                  = azurerm_kubernetes_managed_namespace.test.name
  kubernetes_cluster_id = azurerm_kubernetes_managed_namespace.test.kubernetes_cluster_id
}
`, KubernetesManagedNamespaceResource{}.complete(data))
}
