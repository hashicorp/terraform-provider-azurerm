// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build !externalprovider

package localprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

// Providers returns what points a test at the provider built from this code under each of the names given: here, the provider run inside the test.
func Providers(testName string, names ...string) (map[string]func() (tfprotov5.ProviderServer, error), map[string]resource.ExternalProvider, error) {
	return framework.ProtoV5ProviderFactoriesInitWithTestName(context.Background(), testName, names...), map[string]resource.ExternalProvider{}, nil
}

// ReadSchema returns the schema of the provider built from this code.
func ReadSchema(ctx context.Context, testName string) (*tfprotov5.GetProviderSchemaResponse, error) {
	server, _, err := framework.ProtoV5ProviderServerFactoryWithTestName(ctx, testName)
	if err != nil {
		return nil, err
	}

	return server().GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
}
