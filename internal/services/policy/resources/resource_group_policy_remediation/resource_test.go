// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resource_group_policy_remediation_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/policyinsights/2021-10-01/remediations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ResourceGroupPolicyRemediationResource struct{}

func TestAccAzureRMResourceGroupPolicyRemediation_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_remediation", "test")
	r := ResourceGroupPolicyRemediationResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccAzureRMResourceGroupPolicyRemediation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_remediation", "test")
	r := ResourceGroupPolicyRemediationResource{}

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

func TestAccAzureRMResourceGroupPolicyRemediation_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_remediation", "test")
	r := ResourceGroupPolicyRemediationResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r ResourceGroupPolicyRemediationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := remediations.ParseProviderRemediationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := policyclient.From(client).RemediationsClient.GetAtResourceGroup(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving Policy Remediation %q: %+v", state.ID, err)
	}

	if resp.Model == nil {
		return nil, fmt.Errorf("retrieving Policy Remediation %q: `model` was nil", state.ID)
	}

	return pointer.To(resp.Model.Properties != nil), nil
}

func (r ResourceGroupPolicyRemediationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-policy-%[1]s"
  location = "%[2]s"
}

resource "azurerm_policy_definition" "test" {
  name         = "acctestDef-%[1]s"
  policy_type  = "Custom"
  mode         = "All"
  display_name = "my-policy-definition"

  policy_rule = <<POLICY_RULE
    {
    "if": {
      "not": {
        "field": "location",
        "in": "[parameters('allowedLocations')]"
      }
    },
    "then": {
      "effect": "audit"
    }
  }
POLICY_RULE

  parameters = <<PARAMETERS
    {
    "allowedLocations": {
      "type": "Array",
      "metadata": {
        "description": "The list of allowed locations for resources.",
        "displayName": "Allowed locations",
        "strongType": "location"
      }
    }
  }
PARAMETERS
}

resource "azurerm_resource_group_policy_assignment" "test" {
  name                 = "acctestpa-rg-%[1]s"
  resource_group_id    = azurerm_resource_group.test.id
  policy_definition_id = azurerm_policy_definition.test.id

  non_compliance_message {
    content = "test"
  }

  parameters = jsonencode({
    "allowedLocations" = {
      "value" = [azurerm_resource_group.test.location]
    }
  })
}
`, data.RandomString, data.Locations.Primary)
}

func (r ResourceGroupPolicyRemediationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_resource_group_policy_remediation" "test" {
  name                 = "acctestremediation-%[2]s"
  resource_group_id    = azurerm_resource_group_policy_assignment.test.resource_group_id
  policy_assignment_id = azurerm_resource_group_policy_assignment.test.id
}
`, r.template(data), data.RandomString)
}

func (r ResourceGroupPolicyRemediationResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_resource_group_policy_remediation" "test" {
  name                           = "acctestremediation-%[2]s"
  resource_group_id              = azurerm_resource_group_policy_assignment.test.resource_group_id
  policy_assignment_id           = azurerm_resource_group_policy_assignment.test.id
  policy_definition_reference_id = "RandomStringWithUppercaseCharacters"
  location_filters               = ["westus"]
  resource_discovery_mode        = "ReEvaluateCompliance"
  failure_percentage             = 0.5
  parallel_deployments           = 3
  resource_count                 = 3
}
`, r.template(data), data.RandomString)
}
