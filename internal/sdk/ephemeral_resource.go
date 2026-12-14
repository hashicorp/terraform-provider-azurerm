// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
)

// EphemeralResource wraps the Framework implementation in an opinionated presentation for the AzureRM provider, where we
// always want a Configure to be present to be able to collect the appropriate metadata from the Provider via the Defaults()
// helper, and optionally override / add settings as needed.
type EphemeralResource interface {
	ephemeral.EphemeralResourceWithConfigure
}

// EphemeralResourceWithClose extends the base interface for resources that have/need a Close() method
type EphemeralResourceWithClose interface { //nolint:deadcode // kept for resources to implement
	EphemeralResource

	ephemeral.EphemeralResourceWithClose
}

// EphemeralResourceWithRenew extends the base interface for resources that have/need a Renew() method
type EphemeralResourceWithRenew interface { //nolint:deadcode // kept for resources to implement
	EphemeralResource

	ephemeral.EphemeralResourceWithRenew
}

type EphemeralResourceWithConfigurationValidation interface { //nolint:deadcode // kept for resources to implement
	EphemeralResource

	ephemeral.EphemeralResourceWithConfigValidators
}

type EphemeralResourceMetadata struct {
	Client ClientProvider

	SubscriptionId string

	Features features.UserFeatures
}

// Defaults configures the EphemeralResource Metadata for client access, Provider Features, and subscriptionId.
func (r *EphemeralResourceMetadata) Defaults(req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(ClientProvider)
	if !ok {
		resp.Diagnostics.AddError("Client Provider Data Error", fmt.Sprintf("invalid provider data supplied, got %+v", req.ProviderData))
		return
	}

	r.Client = c
	acc := c.ClientAccount()
	if acc == nil {
		resp.Diagnostics.AddError("Client Provider Data Error", "the provider has no account details")
		return
	}

	r.SubscriptionId = acc.SubscriptionId
	r.Features = c.UserFeatures()
}

// DecodeOpen performs a Get on the OpenRequest config and attempts to load it into the interface cfg. cfg *must* be a pointer to the struct.
// returns true if successful, false if there is an error diagnostic raised. Any error diags are written directly to the response
func (r *EphemeralResourceMetadata) DecodeOpen(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse, cfg any) bool {
	resp.Diagnostics.Append(req.Config.Get(ctx, cfg)...)

	return !resp.Diagnostics.HasError()
}
