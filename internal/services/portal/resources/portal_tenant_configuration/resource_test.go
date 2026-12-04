// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package portal_tenant_configuration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	portalclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/portal/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/portal/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type PortalTenantConfigurationResource struct{}

func TestAccPortalTenantConfiguration_sequential(t *testing.T) {
	// NOTE: this is a combined test rather than separate split out tests due to
	// Azure only being able provision one default Tenant Configuration at a time
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"resource": {
			"basic":          testAccPortalTenantConfiguration_basic,
			"update":         testAccPortalTenantConfiguration_update,
			"requiresImport": testAccPortalTenantConfiguration_requiresImport,
			"regression":     testAccPortalTenantConfiguration_regressionTest,
		},
	})
}

func testAccPortalTenantConfiguration_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_portal_tenant_configuration", "test")
	r := PortalTenantConfigurationResource{}
	data.ResourceSequentialRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(true),
		},
	}, "")
}

func testAccPortalTenantConfiguration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_portal_tenant_configuration", "test")
	r := PortalTenantConfigurationResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func testAccPortalTenantConfiguration_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_portal_tenant_configuration", "test")
	r := PortalTenantConfigurationResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func testAccPortalTenantConfiguration_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_portal_tenant_configuration", "test")
	r := PortalTenantConfigurationResource{}
	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.basic(false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r PortalTenantConfigurationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.PortalTenantConfigurationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := portalclient.From(client).TenantConfigurationsClient.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r PortalTenantConfigurationResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.PortalTenantConfigurationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := portalclient.From(client).TenantConfigurationsClient.Delete(ctx)
	if err != nil {
		if !response.WasNotFound(resp.HttpResponse) {
			return nil, fmt.Errorf("deleting %s: %+v", *id, err)
		}
	}

	return pointer.To(true), nil
}

func (r PortalTenantConfigurationResource) basic(enforcePrivateMarkdownStorage bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_portal_tenant_configuration" "test" {
  private_markdown_storage_enforced = %t
}
`, enforcePrivateMarkdownStorage)
}

func (r PortalTenantConfigurationResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_portal_tenant_configuration" "import" {
  private_markdown_storage_enforced = azurerm_portal_tenant_configuration.test.private_markdown_storage_enforced
}
`, r.basic(true))
}
