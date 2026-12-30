// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_rule_test

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

func TestAccCdnFrontDoorRule_edgeAction(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_rule", "test")
	r := CdnFrontDoorRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.edgeAction(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("actions.0.edge_action.0.invocation_point").HasValue("ClientRequest"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCdnFrontDoorRule_edgeActionUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_rule", "test")
	r := CdnFrontDoorRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.edgeActionReplacedByOtherAction(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.edgeAction(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.edgeActionReplacedByOtherAction(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCdnFrontDoorRule_edgeActionWithOtherAction(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_rule", "test")
	r := CdnFrontDoorRuleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.edgeActionWithOtherAction(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("`edge_action` cannot be combined with any other action in the `actions` block"),
		},
	})
}

func (r CdnFrontDoorRuleResource) edgeActionTemplate(data acceptance.TestData) string {
	// only an Edge Action with a default version which has successfully deployed code can be invoked by a rule
	code := base64.StdEncoding.EncodeToString([]byte(`function handler(event) {
    event.request.headers["x-acctest"] = "true";
    return event;
}`))

	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cdn_frontdoor_edge_action" "test" {
  name                = "acctestea%[2]d"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_cdn_frontdoor_edge_action_version" "test" {
  name                         = "acctesteav%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[3]s"
}
`, r.template(data), data.RandomInteger, code)
}

func (r CdnFrontDoorRuleResource) edgeAction(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_rule" "test" {
  name                      = "accTestRule%[2]d"
  cdn_frontdoor_rule_set_id = azurerm_cdn_frontdoor_rule_set.test.id
  order                     = 1

  actions {
    edge_action {
      cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
      invocation_point             = "ClientRequest"
    }
  }

  # the Edge Action can only be invoked once its version has code
  depends_on = [azurerm_cdn_frontdoor_edge_action_version.test]
}
`, r.edgeActionTemplate(data), data.RandomInteger)
}

func (r CdnFrontDoorRuleResource) edgeActionReplacedByOtherAction(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_rule" "test" {
  name                      = "accTestRule%[2]d"
  cdn_frontdoor_rule_set_id = azurerm_cdn_frontdoor_rule_set.test.id
  order                     = 1

  actions {
    modify_response_header {
      operator     = "Append"
      header_name  = "x-acctest"
      header_value = "true"
    }
  }

  depends_on = [azurerm_cdn_frontdoor_edge_action_version.test]
}
`, r.edgeActionTemplate(data), data.RandomInteger)
}

func (r CdnFrontDoorRuleResource) edgeActionWithOtherAction(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_rule" "test" {
  name                      = "accTestRule%[2]d"
  cdn_frontdoor_rule_set_id = azurerm_cdn_frontdoor_rule_set.test.id
  order                     = 1

  actions {
    edge_action {
      cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
      invocation_point             = "ClientRequest"
    }

    modify_response_header {
      operator     = "Append"
      header_name  = "x-acctest"
      header_value = "true"
    }
  }

  depends_on = [azurerm_cdn_frontdoor_edge_action_version.test]
}
`, r.edgeActionTemplate(data), data.RandomInteger)
}
