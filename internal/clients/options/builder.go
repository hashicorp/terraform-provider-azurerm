// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Package options builds what every service needs to make its clients: who the provider is signed in as, and the settings and credentials its
// clients share. It links no service, so the acceptance tests can use it without being built with all of them.
package options

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/Azure/go-autorest/autorest"
	"github.com/Azure/go-autorest/autorest/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	sdkautorest "github.com/hashicorp/go-azure-sdk/sdk/auth/autorest"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/resourceproviders"
	"github.com/hashicorp/terraform-provider-azurerm/internal/vcr"
)

// Builder is the provider's configuration, as far as building clients goes.
type Builder struct {
	AuthConfig *auth.Credentials
	Features   features.UserFeatures

	CustomCorrelationRequestID  string
	DisableCorrelationRequestID bool
	DisableTerraformPartnerID   bool
	MetadataHost                string
	PartnerID                   string
	RegisteredResourceProviders resourceproviders.ResourceProviders
	StorageUseAzureAD           bool
	SubscriptionID              string
	TerraformVersion            string
	TestName                    string
}

const azureStackEnvironmentError = `
The AzureRM Provider supports the different Azure Public Clouds - including China, Public,
and US Government - however it does not support Azure Stack due to differences in API and
feature availability`

// Build signs in and returns the account, and the options to hand to each service's `NewClient`.
func Build(ctx context.Context, builder Builder) (*account.ResourceManagerAccount, *common.ClientOptions, error) {
	var err error

	autorest.Count429AsRetry = false
	// Disable the Azure SDK for Go's validation since it's unhelpful for our use-case
	validation.Disabled = true

	// point folks towards the separate Azure Stack Provider when using Azure Stack
	if builder.AuthConfig.Environment.IsAzureStack() {
		return nil, nil, errors.New(azureStackEnvironmentError)
	}

	var resourceManagerAuth, storageAuth, synapseAuth, batchManagementAuth, keyVaultAuth, searchAuth auth.Authorizer

	resourceManagerAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.ResourceManager)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to build authorizer for Resource Manager API: %+v", err)
	}

	storageAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.Storage)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to build authorizer for Storage API: %+v", err)
	}

	keyVaultAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.KeyVault)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to build authorizer for Key Vault API: %+v", err)
	}

	if builder.AuthConfig.Environment.Search.Available() {
		searchAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.Search)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to build authorizer for Search API: %+v", err)
		}
	} else {
		log.Printf("[DEBUG] Skipping building the Search Authorizer since this is not supported in the current Azure Environment")
	}

	if builder.AuthConfig.Environment.Synapse.Available() {
		synapseAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.Synapse)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to build authorizer for Synapse API: %+v", err)
		}
	} else {
		log.Printf("[DEBUG] Skipping building the Synapse Authorizer since this is not supported in the current Azure Environment")
	}

	if builder.AuthConfig.Environment.Batch.Available() {
		batchManagementAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.Batch)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to build authorizer for Batch Management API: %+v", err)
		}
	} else {
		log.Printf("[DEBUG] Skipping building the Batch Management Authorizer since this is not supported in the current Azure Environment")
	}

	// Helper for obtaining endpoint-specific tokens
	authorizerFunc := common.ApiAuthorizerFunc(func(api environments.Api) (auth.Authorizer, error) {
		authorizer, err := auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, api)
		if err != nil {
			return nil, fmt.Errorf("building custom authorizer for API %q: %+v", api.Name(), err)
		}

		return authorizer, nil
	})

	result, err := NewResourceManagerAccount(ctx, *builder.AuthConfig, builder.SubscriptionID, builder.RegisteredResourceProviders)
	if err != nil {
		return nil, nil, fmt.Errorf("building account: %+v", err)
	}

	var managedHSMAuth auth.Authorizer
	if builder.AuthConfig.Environment.ManagedHSM.Available() {
		managedHSMAuth, err = auth.NewAuthorizerFromCredentials(ctx, *builder.AuthConfig, builder.AuthConfig.Environment.ManagedHSM)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to build authorizer for Managed HSM API: %+v", err)
		}
	} else {
		log.Printf("[DEBUG] Skipping building the Managed HSM Authorizer since this is not supported in the current Azure Environment")
	}

	resourceManagerEndpoint, ok := builder.AuthConfig.Environment.ResourceManager.Endpoint()
	if !ok {
		return nil, nil, errors.New("unable to determine resource manager endpoint for the current environment")
	}

	o := &common.ClientOptions{
		Authorizers: &common.Authorizers{
			BatchManagement: batchManagementAuth,
			KeyVault:        keyVaultAuth,
			ManagedHSM:      managedHSMAuth,
			ResourceManager: resourceManagerAuth,
			Search:          searchAuth,
			Storage:         storageAuth,
			Synapse:         synapseAuth,
			AuthorizerFunc:  authorizerFunc,
		},

		AuthConfig:  builder.AuthConfig,
		Environment: builder.AuthConfig.Environment,
		Features:    builder.Features,

		SubscriptionId:   result.SubscriptionId,
		TenantId:         result.TenantId,
		PartnerId:        builder.PartnerID,
		TerraformVersion: builder.TerraformVersion,

		KeyVaultAuthorizer:        sdkautorest.AutorestAuthorizer(keyVaultAuth).BearerAuthorizerCallback(),
		ManagedHSMAuthorizer:      sdkautorest.AutorestAuthorizer(managedHSMAuth).BearerAuthorizerCallback(),
		ResourceManagerAuthorizer: sdkautorest.AutorestAuthorizer(resourceManagerAuth),
		SynapseAuthorizer:         sdkautorest.AutorestAuthorizer(synapseAuth),

		CustomCorrelationRequestID:  builder.CustomCorrelationRequestID,
		DisableCorrelationRequestID: builder.DisableCorrelationRequestID,
		DisableTerraformPartnerID:   builder.DisableTerraformPartnerID,
		SkipProviderReg:             len(builder.RegisteredResourceProviders) == 0,
		StorageUseAzureAD:           builder.StorageUseAzureAD,

		ResourceManagerEndpoint: *resourceManagerEndpoint,
	}

	// go-vcr integration
	// TC_TEST_VIA_VCR can be set to `true` or `record` see the testing guides for more information
	if builder.RecordingWithVCR() {
		if r, err := vcr.GetRecorder(builder.TestName, result.SubscriptionId); err == nil {
			o.Transport = r
		} else {
			return nil, nil, fmt.Errorf("getting vcr recorder: %w", err)
		}
	}

	return result, o, nil
}

// RecordingWithVCR reports whether this build is for a test that records or replays its requests.
func (b Builder) RecordingWithVCR() bool {
	return os.Getenv("TC_TEST_VIA_VCR") != "" && b.TestName != ""
}
