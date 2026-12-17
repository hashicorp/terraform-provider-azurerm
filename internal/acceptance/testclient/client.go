// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package testclient

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

var (
	_clients   = make(map[string]sdk.ClientProvider)
	clientLock = &sync.Mutex{}
)

// Build returns what a test's checks use in place of the provider's client: who the tests are signed in as, and each service's clients.
func Build() (sdk.ClientProvider, error) {
	return BuildWithTestName(CurrentTestName())
}

func BuildWithTestName(testName string) (sdk.ClientProvider, error) {
	clientLock.Lock()
	defer clientLock.Unlock()

	c, ok := _clients[testName]
	if !ok {
		var (
			ctx = context.TODO()

			env *environments.Environment
			err error

			metadataHost = os.Getenv("ARM_METADATA_HOSTNAME")
		)

		envName, exists := os.LookupEnv("ARM_ENVIRONMENT")
		if !exists {
			envName = "public"
		}

		if metadataHost != "" {
			if env, err = environments.FromEndpoint(ctx, "https://"+metadataHost); err != nil {
				return nil, fmt.Errorf("building test client: %+v", err)
			}
		} else if env, err = environments.FromName(envName); err != nil {
			return nil, fmt.Errorf("building test client: %+v", err)
		}

		authConfig := auth.Credentials{
			Environment: *env,
			ClientID:    os.Getenv("ARM_CLIENT_ID"), // lintignore: gradually-deprecated - this is the test client itself signing in, not a test config reusing its credentials
			TenantID:    os.Getenv("ARM_TENANT_ID"),

			ClientCertificatePath:     os.Getenv("ARM_CLIENT_CERTIFICATE_PATH"),
			ClientCertificatePassword: os.Getenv("ARM_CLIENT_CERTIFICATE_PASSWORD"),
			ClientSecret:              os.Getenv("ARM_CLIENT_SECRET"), // lintignore: gradually-deprecated - as above

			EnableAuthenticatingUsingClientCertificate: true,
			EnableAuthenticatingUsingClientSecret:      true,
		}

		clientBuilder := clients.ClientBuilder{
			AuthConfig:        &authConfig,
			TerraformVersion:  os.Getenv("TERRAFORM_CORE_VERSION"),
			Features:          features.Default(),
			StorageUseAzureAD: strings.EqualFold(os.Getenv("ARM_STORAGE_USE_AZUREAD"), "true"),
			SubscriptionID:    os.Getenv("ARM_SUBSCRIPTION_ID"),
			TestName:          testName,
		}

		client, err := clients.Build(ctx, clientBuilder)
		if err != nil {
			return nil, fmt.Errorf("building test client: %+v", err)
		}

		c = client
		_clients[testName] = c
	}

	return c, nil
}
