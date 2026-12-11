// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_key_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/data-plane/keyvault/7-4/keys"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KeyVaultKeyResource struct{}

func TestAccKeyVaultKey_basicEC(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("resource_id").MatchesRegex(regexp.MustCompile(`^/subscriptions/[\w-]+/resourceGroups/[\w-]+/providers/Microsoft.KeyVault/vaults/[\w-]+/keys/[\w-]+/versions/[\w-]+$`)),
				check.That(data.ResourceName).Key("resource_versionless_id").MatchesRegex(regexp.MustCompile(`^/subscriptions/[\w-]+/resourceGroups/[\w-]+/providers/Microsoft.KeyVault/vaults/[\w-]+/keys/[\w-]+$`)),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_importVersionless(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	var version string
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				func(s *terraform.State) error {
					version = s.RootModule().Resources[data.ResourceName].Primary.Attributes["version"]
					return nil
				},
			),
		},
		{
			ResourceName: data.ResourceName,
			ImportState:  true,
			ImportStateIdFunc: func(s *terraform.State) (string, error) {
				rs, ok := s.RootModule().Resources[data.ResourceName]
				if !ok {
					return "", fmt.Errorf("`%s` not found in state", data.ResourceName)
				}
				return rs.Primary.Attributes["versionless_id"], nil
			},
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected 1 imported state, got %d", len(states))
				}
				attrs := states[0].Attributes
				if attrs["version"] != version {
					return fmt.Errorf("expected `version` to be %q, got %q", version, attrs["version"])
				}
				if !strings.HasSuffix(attrs["resource_id"], "/keys/"+attrs["name"]+"/versions/"+version) {
					return fmt.Errorf("expected `resource_id` to name version %q, got %q", version, attrs["resource_id"])
				}
				return nil
			},
		},
	})
}

func TestAccKeyVaultKey_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data),
			ExpectError: acceptance.RequiresImportError("azurerm_key_vault_key"),
		},
	})
}

func TestAccKeyVaultKey_basicECHSM(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicECHSM(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_curveEC(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.curveEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_vault_id"),
	})
}

func TestAccKeyVaultKey_basicRSA(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicRSA(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_basicRSAHSM(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicRSAHSM(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("not_before_date").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("expiration_date").HasValue("2021-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("tags.%").HasValue("1"),
				check.That(data.ResourceName).Key("tags.hello").HasValue("world"),
				check.That(data.ResourceName).Key("versionless_id").HasValue(fmt.Sprintf("https://acctestkv-%s.vault.azure.net/keys/key-%s", data.RandomString, data.RandomString)),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_updateExpirationDate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("not_before_date").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("expiration_date").HasValue("2021-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("tags.%").HasValue("1"),
				check.That(data.ResourceName).Key("tags.hello").HasValue("world"),
				check.That(data.ResourceName).Key("versionless_id").HasValue(fmt.Sprintf("https://acctestkv-%s.vault.azure.net/keys/key-%s", data.RandomString, data.RandomString)),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.expirationDate(data, "2021-01-01T01:02:03Z"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.expirationDate(data, "2022-01-01T01:02:03Z"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.expirationDate(data, "2021-01-01T01:02:03Z"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_softDeleteRecovery(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.softDeleteRecovery(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("not_before_date").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("expiration_date").HasValue("2021-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("tags.%").HasValue("1"),
				check.That(data.ResourceName).Key("tags.hello").HasValue("world"),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config:  r.softDeleteRecovery(data, false),
			Destroy: true,
		},
		{
			Config: r.softDeleteRecovery(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("not_before_date").HasValue("2020-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("expiration_date").HasValue("2021-01-01T01:02:03Z"),
				check.That(data.ResourceName).Key("tags.%").HasValue("1"),
				check.That(data.ResourceName).Key("tags.hello").HasValue("world"),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicRSA(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("key_opts.#").HasValue("6"),
				check.That(data.ResourceName).Key("key_opts.0").HasValue("decrypt"),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.basicUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("key_opts.#").HasValue("5"),
				check.That(data.ResourceName).Key("key_opts.0").HasValue("encrypt"),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_updatedExternally(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - the check changes the resource outside Terraform, so an import would not match
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClient(r.updateExpiryDate("2029-02-02T12:59:00Z")),
			),
			ExpectNonEmptyPlan: true,
		},
		{ // azignore:AZT012 - the check changes the resource outside Terraform, so an import would not match
			Config: r.basicECUpdatedExternally(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClient(r.updateExpiryDate("2050-02-02T12:59:00Z")),
			),
			ExpectNonEmptyPlan: true,
		},
		{ // azignore:AZT012 - the check changes the resource outside Terraform, so an import would not match
			Config: r.basicECUpdatedExternally(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClient(r.updateExpiryDate("2029-02-01T12:59:00Z")),
			),
			ExpectNonEmptyPlan: true,
		},
		{
			Config: r.basicECUpdatedExternally(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config:   r.basicECUpdatedExternally(data),
			PlanOnly: true,
		},
	})
}

func TestAccKeyVaultKey_disappears(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		data.DisappearsStep(acceptance.DisappearsStepData{
			Config:       r.basicEC,
			TestResource: r,
		}),
	})
}

func TestAccKeyVaultKey_disappearsWhenParentKeyVaultDeleted(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - the check deletes the resource, so there is nothing to import
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.destroyParentKeyVault, "azurerm_key_vault.test"),
			),
			ExpectNonEmptyPlan: true,
		},
	})
}

func TestAccKeyVaultKey_withExternalAccessPolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withExternalAccessPolicy(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.withExternalAccessPolicyUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_purge(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config:  r.basicEC(data),
			Destroy: true,
		},
	})
}

func TestAccKeyVaultKey_RotationPolicyWithoutAutoRotation(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.rotationPolicyWithoutAutoRotation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_RotationPolicyWithOnlyAutoRotation(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.rotationPolicyWithOnlyAutoRotation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_RemoveRotationPolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.rotationPolicyWithOnlyAutoRotation(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.basicEC(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_RotationPolicyUpdate(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.rotationPolicyBasic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
		{
			Config: r.rotationPolicyBasicUpdated(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size", "key_vault_id"),
	})
}

func TestAccKeyVaultKey_RotationPolicyUnauthorized(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.rotationPolicyUnauthorized(data),
			ExpectError: regexp.MustCompile("current client lacks permissions to create Key Rotation Policy for Key"),
		},
	})
}

func TestAccKeyVaultKey_releasePolicy(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.releasePolicy(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size"),
		{
			Config: r.releasePolicyUpdated(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size"),
	})
}

func TestAccKeyVaultKey_releasePolicyCustomizeDiff(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_key_vault_key", "test")
	r := KeyVaultKeyResource{}

	data.ResourceTestIgnoreRecreate(t, r, []acceptance.TestStep{
		{
			Config:      r.releasePolicyInvalid(data),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("when `release_policy` is set, `key_type` must be `RSA-HSM` or `EC-HSM`"),
		},
		{
			Config: r.releasePolicyUpdated(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size"),
		{
			Config: r.releasePolicyUpdated(data, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
		},
		data.ImportStep("key_size"),
		{
			Config: r.releasePolicyUpdated(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("key_size"),
		{
			Config: r.releasePolicy(data, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(data.ResourceName, plancheck.ResourceActionReplace),
				},
			},
		},
		data.ImportStep("key_size"),
	})
}

func (r KeyVaultKeyResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	client := keyvaultclient.From(clients)
	subscriptionId := account.From(clients).SubscriptionId

	id, err := keyvault.ParseNestedItemID(state.ID, keyvault.VersionTypeVersioned, keyvault.NestedItemTypeKey)
	if err != nil {
		return nil, err
	}

	subscriptionResourceId := commonids.NewSubscriptionID(subscriptionId)
	keyVaultIdRaw, err := client.KeyVaultIDFromBaseUrl(ctx, subscriptionResourceId, id.KeyVaultBaseURL)
	if err != nil {
		return nil, fmt.Errorf("retrieving the Resource ID the Key Vault at URL %q: %s", id.KeyVaultBaseURL, err)
	}

	if keyVaultIdRaw == nil {
		return nil, fmt.Errorf("retrieving the Resource ID the Key Vault at URL %q: `keyVaultIdRaw` was nil", id.KeyVaultBaseURL)
	}
	keyVaultId, err := commonids.ParseKeyVaultID(*keyVaultIdRaw)
	if err != nil {
		return nil, err
	}

	ok, err := client.Exists(ctx, *keyVaultId)
	if err != nil {
		return nil, fmt.Errorf("checking if key vault %q for Certificate %q in Vault at url %q exists: %+v", *keyVaultId, id.Name, id.KeyVaultBaseURL, err)
	}

	if !ok {
		return nil, fmt.Errorf("key vault %q for Certificate %q in Vault at url %q was not found", *keyVaultId, id.Name, id.KeyVaultBaseURL)
	}

	keysClient := client.DataPlaneKeyVaultClient.Keys.Clone(id.KeyVaultBaseURL)
	keyVersionId := keys.NewKeyversionID(id.KeyVaultBaseURL, id.Name, "")
	resp, err := keysClient.GetKey(ctx, keyVersionId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving Key Vault Key %q: %+v", state.ID, err)
	}

	return pointer.To(resp.Model != nil && resp.Model.Key != nil), nil
}

func (KeyVaultKeyResource) destroyParentKeyVault(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) error {
	ok, err := KeyVaultResource{}.Destroy(ctx, client, state)
	if err != nil {
		return err
	}

	if ok == nil || !*ok {
		return errors.New("deleting parent key vault failed")
	}

	return nil
}

func (KeyVaultKeyResource) updateExpiryDate(expiryDate string) acceptance.ClientCheckFunc {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		if _, ok := ctx.Deadline(); !ok {
			// set timeout if not already set because the new client requires deadline on the ctx
			ctx2, cancel := context.WithTimeout(ctx, time.Minute*5)
			defer cancel()
			ctx = ctx2
		}
		name := state.Attributes["name"]
		keyVaultId, err := commonids.ParseKeyVaultID(state.Attributes["key_vault_id"])
		if err != nil {
			return err
		}

		vaultBaseUrl, err := keyvaultclient.From(clients).BaseUriForKeyVault(ctx, *keyVaultId)
		if err != nil {
			return fmt.Errorf("looking up base uri for Key %q from %q: %+v", name, keyVaultId, err)
		}

		expirationDate, err := time.Parse(time.RFC3339, expiryDate)
		if err != nil {
			return err
		}
		keysClient := keyvaultclient.From(clients).DataPlaneKeyVaultClient.Keys.Clone(*vaultBaseUrl)
		keyVersionId := keys.NewKeyversionID(*vaultBaseUrl, name, "")
		update := keys.KeyUpdateParameters{
			Attributes: &keys.KeyAttributes{
				Exp: pointer.To(expirationDate.Unix()),
			},
		}
		if _, err = keysClient.UpdateKey(ctx, keyVersionId, update); err != nil {
			return fmt.Errorf("updating secret: %+v", err)
		}

		return nil
	}
}

func (KeyVaultKeyResource) Destroy(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	name := state.Attributes["name"]
	keyVaultId, err := commonids.ParseKeyVaultID(state.Attributes["key_vault_id"])
	if err != nil {
		return nil, err
	}

	vaultBaseUrl, err := keyvaultclient.From(client).BaseUriForKeyVault(ctx, *keyVaultId)
	if err != nil {
		return nil, fmt.Errorf("looking up Secret %q vault url from id %q: %+v", name, keyVaultId, err)
	}

	keysClient := keyvaultclient.From(client).DataPlaneKeyVaultClient.Keys.Clone(*vaultBaseUrl)
	keyId := keys.NewKeyID(*vaultBaseUrl, name)
	if _, err := keysClient.DeleteKey(ctx, keyId); err != nil {
		return nil, fmt.Errorf("deleting key vault key: %+v", err)
	}

	return pointer.To(true), nil
}

func (r KeyVaultKeyResource) basicEC(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) basicECUpdatedExternally(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name            = "key-%s"
  key_vault_id    = azurerm_key_vault.test.id
  key_type        = "EC"
  key_size        = 2048
  expiration_date = "2029-02-02T12:59:00Z"

  key_opts = [
    "sign",
    "verify",
  ]

  tags = {
    Rick = "Morty"
  }
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_key_vault_key" "import" {
  name         = azurerm_key_vault_key.test.name
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]
}
`, r.basicEC(data))
}

func (r KeyVaultKeyResource) basicRSA(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) basicRSAHSM(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA-HSM"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]
}
`, r.templatePremium(data), data.RandomString)
}

func (r KeyVaultKeyResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name            = "key-%s"
  key_vault_id    = azurerm_key_vault.test.id
  key_type        = "RSA"
  key_size        = 2048
  not_before_date = "2020-01-01T01:02:03Z"
  expiration_date = "2021-01-01T01:02:03Z"

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]

  tags = {
    "hello" = "world"
  }
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) expirationDate(data acceptance.TestData, expirationDate string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name            = "key-%s"
  key_vault_id    = azurerm_key_vault.test.id
  key_type        = "RSA"
  key_size        = 2048
  not_before_date = "2020-01-01T01:02:03Z"
  expiration_date = "%s"

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]

  tags = {
    "hello" = "world"
  }
}
`, r.templateStandard(data), data.RandomString, expirationDate)
}

func (r KeyVaultKeyResource) basicUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) curveEC(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  curve        = "P-521"

  key_opts = [
    "sign",
    "verify",
  ]
}
`, r.templateStandard(data), data.RandomString)
}

func (r KeyVaultKeyResource) basicECHSM(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC-HSM"
  curve        = "P-521"

  key_opts = [
    "sign",
    "verify",
  ]
}
`, r.templatePremium(data), data.RandomString)
}

func (r KeyVaultKeyResource) softDeleteRecovery(data acceptance.TestData, purge bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy    = "%t"
      recover_soft_deleted_key_vaults = true
    }
  }
}

%s

resource "azurerm_key_vault_key" "test" {
  name            = "key-%s"
  key_vault_id    = azurerm_key_vault.test.id
  key_type        = "RSA"
  key_size        = 2048
  not_before_date = "2020-01-01T01:02:03Z"
  expiration_date = "2021-01-01T01:02:03Z"

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]

  tags = {
    "hello" = "world"
  }
}
`, purge, r.templateStandard(data), data.RandomString)
}

func (KeyVaultKeyResource) withExternalAccessPolicy(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_client_config" "current" {
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv-%s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7

  tags = {
    environment = "accTest"
  }
}

resource "azurerm_key_vault_access_policy" "test" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.current.tenant_id
  object_id    = data.azurerm_client_config.current.object_id

  key_permissions = [
    "Create",
    "Delete",
    "Get",
    "Purge",
    "Recover",
    "Update",
    "GetRotationPolicy",
  ]

  secret_permissions = [
    "Delete",
    "Get",
    "Set",
  ]
}

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  depends_on = [azurerm_key_vault_access_policy.test]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString)
}

func (KeyVaultKeyResource) withExternalAccessPolicyUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_client_config" "current" {
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv-%s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7

  tags = {
    environment = "accTest"
  }
}

resource "azurerm_key_vault_access_policy" "test" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.current.tenant_id
  object_id    = data.azurerm_client_config.current.object_id

  key_permissions = [
    "Create",
    "Delete",
    "Encrypt",
    "Get",
    "Purge",
    "Recover",
    "Update",
    "GetRotationPolicy",
  ]

  secret_permissions = [
    "Delete",
    "Get",
    "Set",
  ]
}

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  depends_on = [azurerm_key_vault_access_policy.test]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, data.RandomString)
}

func (r KeyVaultKeyResource) templateStandard(data acceptance.TestData) string {
	return r.template(data, "standard")
}

func (r KeyVaultKeyResource) templatePremium(data acceptance.TestData) string {
	return r.template(data, "premium")
}

func (KeyVaultKeyResource) template(data acceptance.TestData, sku string) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv-%s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "%s"
  soft_delete_retention_days = 7

  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = data.azurerm_client_config.current.object_id

    key_permissions = [
      "Create",
      "Delete",
      "Get",
      "Purge",
      "Recover",
      "Update",
      "SetRotationPolicy",
      "GetRotationPolicy",
      "Rotate",
    ]

    secret_permissions = [
      "Delete",
      "Get",
      "Set",
    ]
  }

  tags = {
    environment = "Production"
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, sku)
}

func (r KeyVaultKeyResource) rotationPolicyWithoutAutoRotation(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  rotation_policy {
    expire_after         = "P60D"
    notify_before_expiry = "P7D"
  }
}
`, r.template(data, "standard"), data.RandomString)
}

func (r KeyVaultKeyResource) rotationPolicyWithOnlyAutoRotation(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  rotation_policy {
    automatic {
      time_after_creation = "P31D"
    }
  }
}
`, r.template(data, "standard"), data.RandomString)
}

func (r KeyVaultKeyResource) rotationPolicyUnauthorized(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_key_vault" "test" {
  name                       = "acctestkv-%s"
  location                   = azurerm_resource_group.test.location
  resource_group_name        = azurerm_resource_group.test.name
  rbac_authorization_enabled = false
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "%s"
  soft_delete_retention_days = 7

  access_policy {
    tenant_id = data.azurerm_client_config.current.tenant_id
    object_id = data.azurerm_client_config.current.object_id

    key_permissions = [
      "Create",
      "Delete",
      "Get",
      "Purge",
      "Recover",
      "Update",
    ]

    secret_permissions = [
      "Delete",
      "Get",
      "Set",
    ]
  }

  tags = {
    environment = "Production"
  }
}

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  rotation_policy {
    automatic {
      time_after_creation = "P31D"
    }
  }
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, "standard", data.RandomString)
}

func (r KeyVaultKeyResource) rotationPolicyBasic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  rotation_policy {
    automatic {
      time_before_expiry = "P30D"
    }

    expire_after         = "P60D"
    notify_before_expiry = "P7D"
  }
}
`, r.template(data, "standard"), data.RandomString)
}

func (r KeyVaultKeyResource) rotationPolicyBasicUpdated(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  rotation_policy {
    automatic {
      time_before_expiry = "P31D"
    }

    expire_after         = "P61D"
    notify_before_expiry = "P8D"
  }
}
`, r.template(data, "standard"), data.RandomString)
}

func (r KeyVaultKeyResource) releasePolicy(data acceptance.TestData, immutable bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%[2]d"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC-HSM"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  release_policy {
    immutable = %t
    json      = <<-EOT
      {
        "anyOf": [
          {
            "authority": "https://sharedcac.cac.attest.azure.net",
            "allOf": [
              {
                "claim": "x-ms-compliance-status",
                "equals": "azure-compliant-cvm"
              }
            ]
          }
        ],
        "version": "0.2"
      }
EOT
  }
}
`, r.templatePremium(data), data.RandomInteger, immutable)
}

func (r KeyVaultKeyResource) releasePolicyUpdated(data acceptance.TestData, immutable bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%[2]d"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC-HSM"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  release_policy {
    immutable = %t
    json      = <<-EOT
      {
        "anyOf": [
          {
            "authority": "https://sharedcac.cac.attest.azure.net",
            "allOf": [
              {
                "claim": "x-ms-compliance-status",
                "equals": "azure-compliant-cvm"
              },
              {
                "anyOf": [
                  {
                    "claim": "x-ms-attestation-type",
                    "equals": "tdxvm"
                  },
                  {
                    "claim": "x-ms-attestation-type",
                    "equals": "sevsnpvm"
                  }
                ]
              }
            ]
          }
        ],
        "version": "1.0.0"
      }
EOT
  }
}
`, r.templatePremium(data), data.RandomInteger, immutable)
}

func (r KeyVaultKeyResource) releasePolicyInvalid(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_key_vault_key" "test" {
  name         = "key-%[2]d"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "EC"
  key_size     = 2048

  key_opts = [
    "sign",
    "verify",
  ]

  release_policy {
    json = <<-EOT
      {
        "anyOf": [
          {
            "authority": "https://sharedcac.cac.attest.azure.net",
            "allOf": [
              {
                "claim": "x-ms-compliance-status",
                "equals": "azure-compliant-cvm"
              }
            ]
          }
        ],
        "version": "0.2"
      }
EOT
  }
}
`, r.templatePremium(data), data.RandomInteger)
}
