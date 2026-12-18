// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_subscription_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
)

type ApiManagementSubscriptionKeysEphemeral struct{}

func TestAccEphemeralApiManagementSubscriptionKeys_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "ephemeral.azurerm_api_management_subscription_keys", "test")
	r := ApiManagementSubscriptionKeysEphemeral{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.10.0"))),
		},
		ProtoV6ProviderFactories: acceptance.EchoProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("primary_key"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("secondary_key"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func (ApiManagementSubscriptionKeysEphemeral) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

ephemeral "azurerm_api_management_subscription_keys" "test" {
  api_management_subscription_id = azurerm_api_management_subscription.test.id
}

provider "echo" {
  data = ephemeral.azurerm_api_management_subscription_keys.test
}

resource "echo" "test" {}
`, ApiManagementSubscriptionResource{}.basic(data))
}
