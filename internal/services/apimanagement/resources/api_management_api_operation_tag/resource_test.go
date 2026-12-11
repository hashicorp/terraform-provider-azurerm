// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_api_operation_tag_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/apioperationtag"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ApiManagementApiOperationTagResource struct{}

func TestAccApiManagementApiOperationTag_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccApiManagementApiOperationTag_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}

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

func TestAccApiManagementApiOperationTag_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccApiManagementApiOperationTag_basic_withDisplayNameBackwardCompatibility(t *testing.T) {
	if features.SixPointOh() {
		t.Skip("Skipping since `display_name` is deprecated and will be removed in 6.0")
	}

	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic_withDisplayNameBackwardCompatibility(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccApiManagementApiOperationTag_requiresImport_withDisplayNameBackwardCompatibility(t *testing.T) {
	if features.SixPointOh() {
		t.Skip("Skipping since `display_name` is deprecated and will be removed in 6.0")
	}

	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic_withDisplayNameBackwardCompatibility(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport_withDisplayNameBackwardCompatibility),
	})
}

func TestAccApiManagementApiOperationTag_update_withDisplayNameBackwardCompatibility(t *testing.T) {
	if features.SixPointOh() {
		t.Skip("Skipping since `display_name` is deprecated and will be removed in 6.0")
	}

	data := acceptance.BuildTestData(t, "azurerm_api_management_api_operation_tag", "test")
	r := ApiManagementApiOperationTagResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic_withDisplayNameBackwardCompatibility(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update_withDisplayNameBackwardCompatibility(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic_withDisplayNameBackwardCompatibility(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (ApiManagementApiOperationTagResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := apioperationtag.ParseOperationTagID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := apimanagementclient.From(clients).ApiOperationTagClient.TagGetByOperation(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %q: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil && resp.Model.Id != nil), nil
}

func (r ApiManagementApiOperationTagResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_tag" "test" {
  api_management_id = azurerm_api_management.test.id
  name              = "acctest-Tag-%d"
  display_name      = "Display-Tag"
}

resource "azurerm_api_management_api_operation_tag" "test" {
  api_operation_id = azurerm_api_management_api_operation.test.id
  name             = azurerm_api_management_tag.test.name
}
`, ApiManagementApiOperationResource{}.basic(data), data.RandomInteger)
}

func (r ApiManagementApiOperationTagResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_api_operation_tag" "import" {
  api_operation_id = azurerm_api_management_api_operation_tag.test.api_operation_id
  name             = azurerm_api_management_api_operation_tag.test.name
}
`, r.basic(data))
}

func (r ApiManagementApiOperationTagResource) basic_withDisplayNameBackwardCompatibility(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_api_operation_tag" "test" {
  api_operation_id = azurerm_api_management_api_operation.test.id
  name             = "acctest-Op-Tag-%d"
  display_name     = "Display-Op-Tag"
}
`, ApiManagementApiOperationResource{}.basic(data), data.RandomInteger)
}

func (r ApiManagementApiOperationTagResource) requiresImport_withDisplayNameBackwardCompatibility(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_api_operation_tag" "import" {
  api_operation_id = azurerm_api_management_api_operation_tag.test.api_operation_id
  name             = azurerm_api_management_api_operation_tag.test.name
  display_name     = azurerm_api_management_api_operation_tag.test.display_name
}
`, r.basic_withDisplayNameBackwardCompatibility(data))
}

func (r ApiManagementApiOperationTagResource) update_withDisplayNameBackwardCompatibility(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_api_management_api_operation_tag" "test" {
  api_operation_id = azurerm_api_management_api_operation.test.id
  name             = "acctest-Op-Tag-%d"

  display_name = "Display-Op-Tag Updated"
}
`, ApiManagementApiOperationResource{}.basic(data), data.RandomInteger)
}
