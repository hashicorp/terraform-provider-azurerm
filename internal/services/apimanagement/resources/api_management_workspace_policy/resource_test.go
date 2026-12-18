// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_workspace_policy_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2024-05-01/workspacepolicy"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApiManagementWorkspacePolicyResource struct{}

func TestAccApiManagementWorkspacePolicy_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_workspace_policy", "test")
	r := ApiManagementWorkspacePolicyResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccApiManagementWorkspacePolicy_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_workspace_policy", "test")
	r := ApiManagementWorkspacePolicyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("xml_content").HasValue(r.basicPolicyXml()+"\n"),
			),
		},
		{
			ResourceName:            data.ResourceName,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"xml_content", "xml_link"},
			ImportStateCheck:        checkImportedPolicyContent(r.basicPolicyXml()),
		},
	})
}

func TestAccApiManagementWorkspacePolicy_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_workspace_policy", "test")
	r := ApiManagementWorkspacePolicyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("xml_link"),
	})
}

func TestAccApiManagementWorkspacePolicy_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_workspace_policy", "test")
	r := ApiManagementWorkspacePolicyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("xml_link"),
		{
			Config: r.updated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("xml_link"),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("xml_content").HasValue(r.basicPolicyXml()+"\n"),
			),
		},
		{
			ResourceName:            data.ResourceName,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"xml_content", "xml_link"},
			ImportStateCheck:        checkImportedPolicyContent(r.basicPolicyXml()),
		},
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("xml_link"),
	})
}

func (ApiManagementWorkspacePolicyResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := workspacepolicy.ParseWorkspaceID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := apimanagementclient.From(clients).WorkspacePolicyClient.Get(ctx, *id, workspacepolicy.DefaultGetOperationOptions())
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r ApiManagementWorkspacePolicyResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_api_management_workspace_policy" "test" {
  api_management_workspace_id = azurerm_api_management_workspace.test.id

  xml_content = <<XML
%s
XML
}
`, r.template(data), r.basicPolicyXml())
}

func (r ApiManagementWorkspacePolicyResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_api_management_workspace_policy" "test" {
  api_management_workspace_id = azurerm_api_management_workspace.test.id
  xml_link                    = "https://raw.githubusercontent.com/hashicorp/terraform-provider-azurerm/main/internal/services/apimanagement/resources/api_management_workspace_policy/testdata/api_management_policy_test.xml"
}
`, r.template(data))
}

func (r ApiManagementWorkspacePolicyResource) updated(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_api_management_workspace_policy" "test" {
  api_management_workspace_id = azurerm_api_management_workspace.test.id
  xml_link                    = "https://raw.githubusercontent.com/hashicorp/terraform-provider-azurerm/main/internal/services/apimanagement/resources/api_management_workspace_policy/testdata/api_management_policy_update_test.xml"
}
`, r.template(data))
}

func (ApiManagementWorkspacePolicyResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_api_management" "test" {
  name                = "acctestAM-%d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  publisher_name      = "pub1"
  publisher_email     = "pub1@email.com"
  sku_name            = "Premium_1"
}

resource "azurerm_api_management_workspace" "test" {
  name              = "acctestws-%d"
  api_management_id = azurerm_api_management.test.id
  display_name      = "Test Workspace"
  description       = "Test workspace for policy"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (ApiManagementWorkspacePolicyResource) basicPolicyXml() string {
	return `<policies>
  <inbound>
    <find-and-replace from="xyz" to="abc" />
  </inbound>
</policies>`
}

func checkImportedPolicyContent(expected string) func([]*pluginsdk.InstanceState) error {
	return func(states []*pluginsdk.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported policy, got %d", len(states))
		}

		importedContent := states[0].Attributes["xml_content"]
		if !helpers.XmlWithDotNetInterpolationsDiffSuppress("xml_content", expected, importedContent, nil) {
			return fmt.Errorf("imported xml_content differs from the expected policy: expected %q, got %q", expected, importedContent)
		}

		return nil
	}
}
