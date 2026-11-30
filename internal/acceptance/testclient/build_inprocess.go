// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build !externalprovider

package testclient

import (
	"context"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/options"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

// build returns the provider's own client, which a test built this way already has every service for.
func build(ctx context.Context, builder options.Builder) (sdk.ClientProvider, error) {
	client, err := clients.Build(ctx, builder)
	if err != nil {
		return nil, err
	}

	return client, nil
}
