// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_member_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

func TestAccKubernetesFleetMember_labels(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_member", "test")
	r := KubernetesFleetMemberResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withLabels(data, `labels = { environment = "test" }`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("labels.environment").HasValue("test"),
			),
		},
		data.ImportStep(),
		{
			Config: r.withLabels(data, `labels = { environment = "production", region = "west" }`),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("labels.environment").HasValue("production"),
				check.That(data.ResourceName).Key("labels.region").HasValue("west"),
			),
		},
		data.ImportStep(),
		{
			Config: r.withLabels(data, ""),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("labels.%").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func (r KubernetesFleetMemberResource) withLabels(data acceptance.TestData, labels string) string {
	return fmt.Sprintf(`
%s

provider "azurerm" {
  features {}
}

resource "azurerm_kubernetes_fleet_member" "test" {
  kubernetes_cluster_id = azurerm_kubernetes_cluster.test.id
  kubernetes_fleet_id   = azurerm_kubernetes_fleet_manager.test.id
  name                  = "acctestkfm-${var.random_string}"
  %s
}
`, r.template(data), labels)
}
