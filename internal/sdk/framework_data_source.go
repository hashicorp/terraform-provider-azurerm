// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
)

type DataSourceMetadata struct { //nolint:deadcode // kept for resources to use
	Client ClientProvider

	SubscriptionId string

	TimeoutRead time.Duration

	Features features.UserFeatures
}

// Defaults configures the Data Source Metadata for client access, Provider Features, and subscriptionId.
func (r *DataSourceMetadata) Defaults(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) { //nolint:deadcode // kept for resources to use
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

	r.TimeoutRead = 5 * time.Minute
}

// DecodeRead is a helper function to populate the Data Source model from the user config and writes any diags back to the ReadResponse
func (r *DataSourceMetadata) DecodeRead(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse, config any) { //nolint:deadcode // kept for resources to use
	resp.Diagnostics.Append(req.Config.Get(ctx, config)...)
}

type FrameworkWrappedDataSource interface {
	ModelObject() any

	ResourceType() string

	Schema(_ context.Context, _ datasource.SchemaRequest, response *datasource.SchemaResponse)

	Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse, metadata ResourceMetadata, state any)
}

// FrameworkWrappedDataSourceWithConfigure provides an interface for data sources that need custom configuration beyond the standard wrapped Configure()
type FrameworkWrappedDataSourceWithConfigure interface {
	FrameworkWrappedDataSource

	Configure(ctx context.Context, request datasource.ConfigureRequest, response *datasource.ConfigureResponse, metadata ResourceMetadata)
}
