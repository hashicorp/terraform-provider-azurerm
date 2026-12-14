// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package federated_identity_credential_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/managedidentity/2024-11-30/federatedidentitycredentials"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	managedidentityclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedidentity/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type FederatedIdentityCredentialResource struct{}

func TestAccFederatedIdentityCredential_sequential(t *testing.T) {
	acceptance.RunTestsInSequence(t, map[string]map[string]func(t *testing.T){
		"federatedIdentityCredential": {
			"basic":            testAccFederatedIdentityCredential_basic,
			"list":             testAccFederatedIdentityCredential_list,
			"requiresImport":   testAccFederatedIdentityCredential_requiresImport,
			"resourceIdentity": testAccFederatedIdentityCredential_resourceIdentity,
		},
	})
}

func testAccFederatedIdentityCredential_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_federated_identity_credential", "test")
	r := FederatedIdentityCredentialResource{}

	rg := *regexp.MustCompile(`-updated`)

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("user_assigned_identity_id").Exists(),
				check.That(data.ResourceName).Key("audience.0").HasValue("foo"),
				check.That(data.ResourceName).Key("issuer").HasValue("https://foo"),
				check.That(data.ResourceName).Key("subject").HasValue("foo"),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("audience.0").MatchesRegex(&rg),
				check.That(data.ResourceName).Key("issuer").MatchesRegex(&rg),
				check.That(data.ResourceName).Key("subject").MatchesRegex(&rg),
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

func testAccFederatedIdentityCredential_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_federated_identity_credential", "test")
	r := FederatedIdentityCredentialResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func (r FederatedIdentityCredentialResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := federatedidentitycredentials.ParseFederatedIdentityCredentialID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := managedidentityclient.From(clients).V20241130.FederatedIdentityCredentials.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %+v", *id, err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r FederatedIdentityCredentialResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s
resource "azurerm_federated_identity_credential" "test" {
  audience                  = ["foo"]
  issuer                    = "https://foo"
  name                      = "acctest-${local.random_integer}"
  user_assigned_identity_id = azurerm_user_assigned_identity.test.id
  subject                   = "foo"
}
`, r.template(data))
}

func (r FederatedIdentityCredentialResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s
resource "azurerm_federated_identity_credential" "test" {
  audience                  = ["foo-updated"]
  issuer                    = "https://foo-updated"
  name                      = "acctest-${local.random_integer}"
  user_assigned_identity_id = azurerm_user_assigned_identity.test.id
  subject                   = "foo-updated"
}
`, r.template(data))
}

func (r FederatedIdentityCredentialResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s
resource "azurerm_federated_identity_credential" "import" {
  audience                  = ["foo"]
  issuer                    = "https://foo"
  name                      = "acctest-${local.random_integer}"
  user_assigned_identity_id = azurerm_user_assigned_identity.test.id
  subject                   = "foo"
}
`, r.basic(data))
}

func (r FederatedIdentityCredentialResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}
locals {
  random_integer   = %[1]d
  primary_location = %[2]q
}
resource "azurerm_resource_group" "test" {
  name     = "acctestrg-${local.random_integer}"
  location = local.primary_location
}

resource "azurerm_user_assigned_identity" "test" {
  location            = azurerm_resource_group.test.location
  name                = "acctestuai-${local.random_integer}"
  resource_group_name = azurerm_resource_group.test.name
}
`, data.RandomInteger, data.Locations.Primary)
}
