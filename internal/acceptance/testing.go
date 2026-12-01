// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"
)

func PreCheck(t *testing.T) {
	if err := checkEnvironmentVariables(); err != nil {
		t.Fatal(err)
	}
}

func checkEnvironmentVariables() error {
	useCLI, err := testclient.AzureCLIAuthEnabled()
	if err != nil {
		return err
	}

	variables := []string{
		"ARM_SUBSCRIPTION_ID",
		"ARM_TENANT_ID",
		"ARM_TEST_LOCATION",
		"ARM_TEST_LOCATION_ALT",
		"ARM_TEST_LOCATION_ALT2",
	}
	// LOCAL ONLY, DO NOT COMMIT: CLI login supplies credentials, but explicit targets and locations
	// remain mandatory so local tests cannot silently use a different subscription or tenant.
	if !useCLI {
		variables = append([]string{"ARM_CLIENT_ID", "ARM_CLIENT_SECRET"}, variables...)
	}

	for _, variable := range variables {
		value := os.Getenv(variable)
		if value == "" {
			return fmt.Errorf("`%s` must be set for acceptance tests!", variable)
		}
	}

	return nil
}

func EnvironmentName() string {
	envName, exists := os.LookupEnv("ARM_ENVIRONMENT")
	if !exists {
		envName = "public"
	}

	return envName
}

func GetAuthConfig(t *testing.T) *auth.Credentials {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("Acceptance test skipped unless env '%s' set", resource.EnvTfAcc)
		return nil
	}

	var (
		ctx = context.TODO()

		env *environments.Environment
		err error

		envName      = EnvironmentName()
		metadataHost = os.Getenv("ARM_METADATA_HOSTNAME")
	)

	if metadataHost != "" {
		if env, err = environments.FromEndpoint(ctx, "https://"+metadataHost); err != nil {
			t.Fatalf("building test client: %+v", err)
			return nil
		}
	} else if env, err = environments.FromName(envName); err != nil {
		t.Fatalf("building test client: %+v", err)
		return nil
	}

	config, err := testclient.AuthConfigFromEnvironment(*env)
	if err != nil {
		t.Fatalf("building test credentials: %+v", err)
		return nil
	}

	return config
}

func RequiresImportError(resourceName string) *regexp.Regexp {
	message := `to\s+be\s+managed\s+via\s+Terraform\s+this\s+resource\s+needs\s+to\s+be\s+imported\s+into\s+the\s+State\.\s+Please\s+see\s+the\s+resource\s+documentation\s+for\s+%q\s+for\s+more\s+information`
	return regexp.MustCompile(fmt.Sprintf(message, resourceName))
}

func RequiresImportAssociationError(resourceName string) *regexp.Regexp {
	message := `to\s+be\s+managed\s+via\s+Terraform\s+this\s+association\s+needs\s+to\s+be\s+imported\s+into\s+the\s+State\.\s+Please\s+see\s+the\s+resource\s+documentation\s+for\s+%q\s+for\s+more\s+information`
	return regexp.MustCompile(fmt.Sprintf(message, resourceName))
}
