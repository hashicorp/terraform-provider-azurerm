// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resource_group_policy_exemption_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ResourceGroupPolicyExemptionResource struct{}

func TestAccAzureRMResourceGroupPolicyExemption_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_exemption", "test")
	r := ResourceGroupPolicyExemptionResource{}
	endDate := time.Now().UTC().Add(time.Hour * 24).Format(time.RFC3339)

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, endDate),
		},
	}, "")
}

func TestAccAzureRMResourceGroupPolicyExemption_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_exemption", "test")
	r := ResourceGroupPolicyExemptionResource{}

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

func TestAccAzureRMResourceGroupPolicyExemption_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_exemption", "test")
	r := ResourceGroupPolicyExemptionResource{}
	endDate := time.Now().UTC().Add(time.Hour * 24).Format(time.RFC3339)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data, endDate),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccAzureRMResourceGroupPolicyExemption_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_group_policy_exemption", "test")
	r := ResourceGroupPolicyExemptionResource{}
	endDate := time.Now().UTC().Add(time.Hour * 24).Format(time.RFC3339)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data, endDate),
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

func (r ResourceGroupPolicyExemptionResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.ResourceGroupPolicyExemptionID(state.ID)
	if err != nil {
		return nil, err
	}

	resourceGroupId := commonids.NewResourceGroupID(id.SubscriptionId, id.ResourceGroup)

	resp, err := policyclient.From(client).ExemptionsClient.Get(ctx, resourceGroupId.ID(), id.PolicyExemptionName)
	if err != nil {
		if !response.WasNotFound(resp.Response.Response) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id.ID(), err)
	}
	return pointer.To(true), nil
}

func (r ResourceGroupPolicyExemptionResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s
resource "azurerm_resource_group_policy_exemption" "test" {
  name                 = "acctest-exemption-%d"
  resource_group_id    = azurerm_resource_group.test.id
  policy_assignment_id = azurerm_resource_group_policy_assignment.test.id
  exemption_category   = "Mitigated"
}
`, ResourceGroupAssignmentTestResource{}.withBuiltInPolicySetBasic(data), data.RandomInteger)
}

func (r ResourceGroupPolicyExemptionResource) complete(data acceptance.TestData, endDate string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_resource_group_policy_exemption" "test" {
  name                 = "acctest-exemption-%d"
  resource_group_id    = azurerm_resource_group.test.id
  policy_assignment_id = azurerm_resource_group_policy_assignment.test.id
  exemption_category   = "Waiver"

  display_name = "Policy Exemption for acceptance test"
  description  = "Policy Exemption created in an acceptance test"
  expires_on   = "%[3]s"

  metadata = <<METADATA
    {
        "foo": "bar"
    }
METADATA
}
`, ResourceGroupAssignmentTestResource{}.withBuiltInPolicySetBasic(data), data.RandomInteger, endDate)
}
