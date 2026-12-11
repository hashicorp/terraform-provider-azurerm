// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_update_run_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

func TestAccKubernetesFleetUpdateRun_gates(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_kubernetes_fleet_update_run", "test")
	r := KubernetesFleetUpdateRunResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withGates(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("stage.0.after_gate.0.display_name").HasValue("stage approval"),
				check.That(data.ResourceName).Key("stage.0.group.0.before_gate.0.type").HasValue("Approval"),
				check.That(data.ResourceName).Key("stage.0.max_concurrency").HasValue("50%"),
			),
		},
		data.ImportStep(),
		{
			Config: r.withGates(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("stage.0.after_gate.#").HasValue("0"),
				check.That(data.ResourceName).Key("stage.0.group.0.before_gate.#").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func (r KubernetesFleetUpdateRunResource) withGates(data acceptance.TestData, enabled bool) string {
	stageFields, groupFields := "", ""
	if enabled {
		stageFields = `max_concurrency = "50%"
    after_gate {
      type         = "Approval"
      display_name = "stage approval"
    }`
		groupFields = `max_concurrency = "1"
      before_gate {
        type = "Approval"
      }`
	}
	return fmt.Sprintf(`
%s
resource "azurerm_kubernetes_fleet_update_run" "test" {
  name                        = "acctestfus-%d"
  kubernetes_fleet_manager_id = azurerm_kubernetes_fleet_manager.test.id
  managed_cluster_update {
    upgrade {
      type = "NodeImageOnly"
    }
  }
  stage {
    name = "stage"
    %s
    group {
      name = "acctestfus-%d"
      %s
    }
  }
  depends_on = [azurerm_kubernetes_fleet_member.test]
}
`, r.template(data), data.RandomInteger, stageFields, data.RandomInteger, groupFields)
}
