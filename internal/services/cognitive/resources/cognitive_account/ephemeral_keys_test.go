// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_test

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

type CognitiveAccountKeysEphemeral struct{}

func TestAccEphemeralCognitiveAccountKeys_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "ephemeral.azurerm_cognitive_account_keys", "test")
	r := CognitiveAccountKeysEphemeral{}

	acceptance.ParallelTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.10.0"))),
		},
		ProtoV6ProviderFactories: acceptance.EchoProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: r.basic(data),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("primary_access_key"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("secondary_access_key"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func (CognitiveAccountKeysEphemeral) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

ephemeral "azurerm_cognitive_account_keys" "test" {
  cognitive_account_id = azurerm_cognitive_account.test.id
}

provider "echo" {
  data = ephemeral.azurerm_cognitive_account_keys.test
}

resource "echo" "test" {}
`, CognitiveAccountResource{}.basic(data))
}
