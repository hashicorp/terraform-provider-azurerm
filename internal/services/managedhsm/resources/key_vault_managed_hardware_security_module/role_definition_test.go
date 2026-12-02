// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	managedhsmclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource struct{}

func testAccKeyVaultManagedHardwareSecurityModuleRoleDefinition_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_managed_hardware_security_module_role_definition", "test")
	r := KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource{}

	data.ResourceSequentialTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

// real test nested in TestAccKeyVaultManagedHardwareSecurityModule, only provide Exists logic here
func (r KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	domainSuffix, ok := account.From(client).Environment.ManagedHSM.DomainSuffix()
	if !ok {
		return nil, errors.New("this Environment doesn't specify the Domain Suffix for Managed HSM")
	}
	id, err := parse.ManagedHSMDataPlaneRoleDefinitionID(state.ID, domainSuffix)
	if err != nil {
		return nil, err
	}

	resp, err := managedhsmclient.From(client).DataPlaneRoleDefinitionsClient.Get(ctx, id.BaseURI(), id.Scope, id.RoleDefinitionName)
	if err != nil {
		return nil, fmt.Errorf("retrieving Type %s: %+v", id, err)
	}
	return pointer.To(resp.RoleDefinitionProperties != nil), nil
}

func (r KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

locals {
  roleTestName = "c9562a52-2bd9-2671-3d89-cea5b4798a6b"
}

resource "azurerm_key_vault_managed_hardware_security_module_role_definition" "test" {
  name           = local.roleTestName
  managed_hsm_id = azurerm_key_vault_managed_hardware_security_module.test.id
  role_name      = "myRole%s"
  description    = "desc foo"
  permission {
    data_actions = [
      "Microsoft.KeyVault/managedHsm/keys/read/action",
      "Microsoft.KeyVault/managedHsm/keys/write/action",
      "Microsoft.KeyVault/managedHsm/keys/encrypt/action",
      "Microsoft.KeyVault/managedHsm/keys/create",
      "Microsoft.KeyVault/managedHsm/keys/delete",
    ]
    not_data_actions = [
      "Microsoft.KeyVault/managedHsm/roleAssignments/read/action",
    ]
  }
}
`, r.template(data), data.RandomString)
}

func (r KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

locals {
  roleTestName = "c9562a52-2bd9-2671-3d89-cea5b4798a6b"
}

resource "azurerm_key_vault_managed_hardware_security_module_role_definition" "test" {
  name           = local.roleTestName
  managed_hsm_id = azurerm_key_vault_managed_hardware_security_module.test.id
  role_name      = "myRole%s"
  description    = "desc foo2"
  permission {
    data_actions = [
      "Microsoft.KeyVault/managedHsm/keys/read/action",
      "Microsoft.KeyVault/managedHsm/keys/write/action",
      "Microsoft.KeyVault/managedHsm/keys/encrypt/action",
      "Microsoft.KeyVault/managedHsm/keys/create",
    ]
    not_data_actions = [
      "Microsoft.KeyVault/managedHsm/roleAssignments/read/action",
      "Microsoft.KeyVault/managedHsm/keys/delete",
    ]
  }
}
`, r.template(data), data.RandomString)
}

func (r KeyVaultManagedHardwareSecurityModuleRoleDefinitionResource) template(data acceptance.TestData) string {
	return KeyVaultManagedHardwareSecurityModuleResource{}.download(data, 3)
}
