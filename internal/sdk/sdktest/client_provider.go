// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Package sdktest holds stand-ins for unit tests of resources and state migrations.
package sdktest

import (
	"context"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

var _ sdk.ClientProvider = ClientProvider{}

// ClientProvider stands in for the provider's client in a unit test. It hands back the account and features it is given and nothing else, so
// a test does not have to build the real client, which links every service. A test that also needs a service's clients embeds this in its
// own type and adds that service's one method, such as `StorageClient()`.
type ClientProvider struct {
	Account  *account.ResourceManagerAccount
	Features features.UserFeatures
}

func (c ClientProvider) ClientAccount() *account.ResourceManagerAccount {
	return c.Account
}

func (c ClientProvider) ClientStopContext() context.Context {
	return context.Background()
}

func (c ClientProvider) UserFeatures() features.UserFeatures {
	return c.Features
}
