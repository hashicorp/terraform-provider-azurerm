// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redis_cache

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redis/2024-11-01/redisresources"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redisclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redis/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ListResource struct{}

var _ sdk.FrameworkListWrappedResource = new(ListResource)

func (ListResource) ResourceFunc() *pluginsdk.Resource {
	return RegisterResource()
}

func (r ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = redisCacheResourceName
}

func (ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	client := redisclient.From(metadata.Client).RedisResourcesClient

	// retrieve the deadline from the supplied context
	deadline, ok := ctx.Deadline()
	if !ok {
		// This *should* never happen given the List Wrapper instantiates a context with a timeout
		sdk.SetResponseErrorDiagnostic(stream, "internal-error", "context had no deadline")
		return
	}

	var data sdk.DefaultListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	results := make([]redisresources.RedisResource, 0)

	subscriptionID := metadata.SubscriptionId
	if !data.SubscriptionId.IsNull() {
		subscriptionID = data.SubscriptionId.ValueString()
	}

	switch {
	case !data.ResourceGroupName.IsNull():
		resp, err := client.RedisListByResourceGroupComplete(ctx, commonids.NewResourceGroupID(subscriptionID, data.ResourceGroupName.ValueString()))
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", redisCacheResourceName), err)
			return
		}

		results = resp.Items
	default:
		resp, err := client.RedisListBySubscriptionComplete(ctx, commonids.NewSubscriptionID(subscriptionID))
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", redisCacheResourceName), err)
			return
		}

		results = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) { //nolint:contextcheck // starts a new context on purpose: the results are read after List has returned
		deadlineCtx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()

		for _, redis := range results {
			result := request.NewListResult(deadlineCtx)
			result.DisplayName = pointer.From(redis.Name)

			rd := RegisterResource().Data(&terraform.InstanceState{})

			// API is returning /Redis/ with capital "R", so need to parse insensitive
			id, err := redisresources.ParseRediIDInsensitively(pointer.From(redis.Id))
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Redis Cache ID", err)
				return
			}
			rd.SetId(id.ID())

			if err := resourceRedisCacheFlatten(deadlineCtx, metadata.Client, rd, id, &redis, request.IncludeResource); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, fmt.Sprintf("encoding `%s` resource data", redisCacheResourceName), err)
				return
			}

			sdk.EncodeListResult(deadlineCtx, rd, &result)
			if result.Diagnostics.HasError() {
				push(result)
				return
			}

			if !push(result) {
				return
			}
		}
	}
}
