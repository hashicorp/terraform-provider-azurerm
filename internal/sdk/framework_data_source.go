// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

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
