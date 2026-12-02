// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package automation_python3_package_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/automation/2024-10-23/python3package"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	automationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/automation/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/automation/resources/automation_python3_package"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Python3PackageResource struct{}

func (a Python3PackageResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := python3package.ParsePython3PackageID(state.ID)
	if err != nil {
		return nil, err
	}
	resp, err := automationclient.From(client).Python3Package.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving Python3Package %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func TestAccPython3Package_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, automation_python3_package.Resource{}.ResourceType(), "test")
	r := Python3PackageResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccPython3Package_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, automation_python3_package.Resource{}.ResourceType(), "test")
	r := Python3PackageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("content_uri", "content_version"),
	})
}

func TestAccPython3Package_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, automation_python3_package.Resource{}.ResourceType(), "test")
	r := Python3PackageResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("content_uri", "content_version", "hash_algorithm", "hash_value"),
	})
}

func (a Python3PackageResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

resource "azurerm_automation_python3_package" "test" {
  name                    = "acctest-%[2]d"
  resource_group_name     = azurerm_resource_group.test.name
  automation_account_name = azurerm_automation_account.test.name
  content_uri             = "https://files.pythonhosted.org/packages/py3/r/requests/requests-2.31.0-py3-none-any.whl"
  content_version         = "2.31.0"
  tags = {
    key = "foo"
  }
}
`, a.template(data), data.RandomInteger)
}

func (a Python3PackageResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`

%s

resource "azurerm_automation_python3_package" "test" {
  name                    = "acctest-%[2]d"
  resource_group_name     = azurerm_resource_group.test.name
  automation_account_name = azurerm_automation_account.test.name
  content_uri             = "https://files.pythonhosted.org/packages/py3/r/requests/requests-2.31.0-py3-none-any.whl"
  content_version         = "2.31.0"
  hash_algorithm          = "sha256"
  hash_value              = "942c5a758f98d790eaed1a29cb6eefc7ffb0d1cf7af05c3d2791656dbd6ad1e1"
  tags = {
    key = "bar"
  }
}
`, a.template(data), data.RandomInteger)
}

func (a Python3PackageResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-auto-%[1]d"
  location = "%[2]s"
}

resource "azurerm_automation_account" "test" {
  name                = "acctest-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Basic"
}
`, data.RandomInteger, data.Locations.Primary)
}
