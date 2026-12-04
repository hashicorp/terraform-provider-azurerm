// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package management_group_policy_remediation_test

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

type ManagementGroupPolicyRemediationResource struct{}

func TestAccAzureRMManagementGroupPolicyRemediation_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_management_group_policy_remediation", "test")
	r := ManagementGroupPolicyRemediationResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccAzureRMManagementGroupPolicyRemediation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_management_group_policy_remediation", "test")
	r := ManagementGroupPolicyRemediationResource{}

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

func TestAccAzureRMManagementGroupPolicyRemediation_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_management_group_policy_remediation", "test")
	r := ManagementGroupPolicyRemediationResource{}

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
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r ManagementGroupPolicyRemediationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := remediations.ParseProviders2RemediationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := policyclient.From(client).RemediationsClient.GetAtManagementGroup(ctx, *id)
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

func (r ManagementGroupPolicyRemediationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_management_group" "test" {
  display_name = "Acceptance Test MgmtGroup %[1]d"
}

data "azurerm_policy_definition" "test" {
  display_name = "Allowed locations"
}

resource "azurerm_management_group_policy_assignment" "test" {
  name                 = "acctestpa-mg-%[2]s"
  management_group_id  = azurerm_management_group.test.id
  policy_definition_id = data.azurerm_policy_definition.test.id
  parameters = jsonencode({
    "listOfAllowedLocations" = {
      "value" = ["%[3]s"]
    }
  })
}
`, data.RandomInteger, data.Locations.Primary, data.Locations.Secondary)
}

func (r ManagementGroupPolicyRemediationResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_management_group_policy_remediation" "test" {
  name                 = "acctestremediation-%[2]s"
  management_group_id  = azurerm_management_group.test.id
  policy_assignment_id = azurerm_management_group_policy_assignment.test.id
}
`, r.template(data), data.RandomString)
}

func (r ManagementGroupPolicyRemediationResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_management_group_policy_remediation" "test" {
  name                = "acctestremediation-%[2]s"
  management_group_id = azurerm_management_group.test.id

  policy_assignment_id           = azurerm_management_group_policy_assignment.test.id
  policy_definition_reference_id = "RandomStringWithUpperCaseCharacters"
  location_filters               = ["%[3]s"]
}
`, r.template(data), data.RandomString, data.Locations.Secondary)
}
