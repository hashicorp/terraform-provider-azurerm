// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
)

// ClientProvider is what the provider hands to every resource: its account, its stop context and its features. It is an interface so that
// internal/sdk and the resources do not have to import internal/clients, which would pull every service's client into each of them.
type ClientProvider interface {
	ClientAccount() *account.ResourceManagerAccount
	ClientStopContext() context.Context
	UserFeatures() features.UserFeatures
}
