// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package framework

import (
	"context"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// schemaReadServer is the plugin SDK's server, except that a request for the full provider schema frees each resource's schema once it is sent
// instead of keeping all of them. It embeds the SDK's own type so the list and action methods the mux looks for are still there.
type schemaReadServer struct {
	*schema.GRPCProviderServer
}

func (s schemaReadServer) GetProviderSchema(ctx context.Context, req *tfprotov5.GetProviderSchemaRequest) (*tfprotov5.GetProviderSchemaResponse, error) {
	done := pluginsdk.ReadingEverySchema()
	defer done()

	return s.GRPCProviderServer.GetProviderSchema(ctx, req)
}

// sdkServer returns the plugin SDK's server for p, wrapped as a schemaReadServer.
func sdkServer(p *schema.Provider) func() tfprotov5.ProviderServer {
	return func() tfprotov5.ProviderServer {
		return schemaReadServer{schema.NewGRPCProviderServer(p)}
	}
}
