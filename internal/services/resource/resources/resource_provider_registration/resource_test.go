// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resource_provider_registration_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2022-09-01/providers"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/resourceproviders/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// NOTE: this can be moved up a level when all the others are

type ResourceProviderRegistrationResource struct{}

func TestAccResourceProviderRegistration_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_provider_registration", "test")
	r := ResourceProviderRegistrationResource{}
	data.ResourceSequentialRegressionTest(t, r, []acceptance.TestStep{
		{
			PreConfig: func() {
				// Last error may cause resource provider still in `Registered` status.Need to unregister it before a new test.
				// Microsoft.PowerPlatform is deliberately not shared with the other tests in this file so that
				// this test cannot collide with them over the same subscription-level singleton.
				if err := r.unRegisterProviders(data.Subscriptions.Primary, "Microsoft.PowerPlatform"); err != nil {
					t.Fatalf("Failed to reset feature registration with error: %+v", err)
				}
			},
			Config: r.basic("Microsoft.PowerPlatform"),
		},
	}, "")
}

func TestAccResourceProviderRegistration_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_provider_registration", "test")
	r := ResourceProviderRegistrationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			PreConfig: func() {
				// Last error may cause resource provider still in `Registered` status.Need to unregister it before a new test.
				if err := r.unRegisterProviders(data.Subscriptions.Primary, "Microsoft.BlockchainTokens"); err != nil {
					t.Fatalf("Failed to reset feature registration with error: %+v", err)
				}
			},
			Config: r.basic("Microsoft.BlockchainTokens"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccResourceProviderRegistration_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_provider_registration", "test")
	r := ResourceProviderRegistrationResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			PreConfig: func() {
				// Last error may cause resource provider still in `Registered` status.Need to unregister it before a new test.
				if err := r.unRegisterProviders(data.Subscriptions.Primary, "Microsoft.AppLink"); err != nil {
					t.Fatalf("Failed to reset feature registration with error: %+v", err)
				}
			},
			Config: r.basic("Microsoft.AppLink"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(func(data acceptance.TestData) string {
			return r.requiresImport("Microsoft.AppLink")
		}),
	})
}

func TestAccResourceProviderRegistration_feature(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_resource_provider_registration", "test")
	r := ResourceProviderRegistrationResource{}

	if data.Subscriptions.Secondary == "" {
		t.Skip("Skipping test as secondary subscription ID was empty. To run this test, set `ARM_SUBSCRIPTION_ID_ALT")
	}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			PreConfig: func() {
				// Last error may cause resource provider still in `Registered` status.Need to unregister it before a new test.
				if err := r.unRegisterProviders(data.Subscriptions.Secondary, "Microsoft.DevCenter"); err != nil {
					t.Fatalf("Failed to reset feature registration with error: %+v", err)
				}
			},
			Config: r.multiFeature(data, true, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.multiFeature(data, true, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.multiFeature(data, false, true),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.multiFeature(data, false, false),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (ResourceProviderRegistrationResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := providers.ParseSubscriptionProviderID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := resourceclient.From(client).ResourceProvidersClient.Get(ctx, *id, providers.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}

		return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	isRegistered := false
	if model := resp.Model; model != nil && model.RegistrationState != nil {
		isRegistered = strings.EqualFold(*model.RegistrationState, "Registered")
	}
	return pointer.To(isRegistered), nil
}

func (ResourceProviderRegistrationResource) basic(name string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
  resource_provider_registrations = "none"
}

resource "azurerm_resource_provider_registration" "test" {
  name = %q
  lifecycle {
    ignore_changes = [feature]
  }
}
`, name)
}

func (r ResourceProviderRegistrationResource) requiresImport(name string) string {
	template := r.basic(name)
	return fmt.Sprintf(`
%s

resource "azurerm_resource_provider_registration" "import" {
  name = azurerm_resource_provider_registration.test.name
}
`, template)
}

func (r ResourceProviderRegistrationResource) unRegisterProviders(subscriptionID string, resourceProviders ...string) error {
	client, err := testclient.Build()
	if err != nil {
		return fmt.Errorf("building client: %+v", err)
	}

	for _, rp := range resourceProviders {
		if err = r.unRegisterProvider(client, subscriptionID, rp); err != nil {
			return err
		}
	}

	return nil
}

func (r ResourceProviderRegistrationResource) unRegisterProvider(client sdk.ClientProvider, subscriptionID, resourceProvider string) error {
	ctx, cancel := context.WithDeadline(account.StopContext(client), time.Now().Add(30*time.Minute))
	defer cancel()

	providersClient := resourceclient.From(client).ResourceProvidersClient
	id := providers.NewSubscriptionProviderID(subscriptionID, resourceProvider)
	provider, err := providersClient.Get(ctx, id, providers.DefaultGetOperationOptions())
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	registrationState := ""
	if model := provider.Model; model != nil && model.RegistrationState != nil {
		registrationState = *model.RegistrationState
	}
	if registrationState == "" {
		return fmt.Errorf("retrieving Resource Provider %q: `registrationState` was nil", resourceProvider)
	}

	if !strings.EqualFold(registrationState, "Registered") {
		return nil
	}

	if _, err := providersClient.Unregister(ctx, id); err != nil {
		return fmt.Errorf("unregistering %s: %+v", id, err)
	}

	pollerType := custompollers.NewResourceProviderRegistrationPollerDefault(providersClient, id, "Unregistered")
	poller := pollers.NewPoller(pollerType, 10*time.Minute, pollers.DefaultNumberOfDroppedConnectionsToAllow)
	if err := poller.PollUntilDone(ctx); err != nil {
		return fmt.Errorf("waiting for %s to become unregistered: %+v", id, err)
	}

	return nil
}

func (ResourceProviderRegistrationResource) multiFeature(data acceptance.TestData, registered1 bool, registered2 bool) string {
	return fmt.Sprintf(`
provider "azurerm" {
  subscription_id = "%[1]s"

  features {}
  resource_provider_registrations = "none"
}

resource "azurerm_resource_provider_registration" "test" {
  name = "Microsoft.DevCenter"
  feature {
    name       = "AutoDeletePreview"
    registered = %[2]t
  }
  feature {
    name       = "DevTunnelsPreview"
    registered = %[3]t
  }

  # ServerlessGpuPreview cannot be registered but is returned by the API
  # FeatureRegistrationUnsupported: unexpected status 409 (409 Conflict) with error: FeatureRegistrationUnsupported: The feature 'ServerlessGpuPreview' does not support registration.
  feature {
    name       = "ServerlessGpuPreview"
    registered = false
  }
}
`, data.Subscriptions.Secondary, registered1, registered2)
}
