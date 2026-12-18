// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/storageaccounts"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ sdk.FrameworkListWrappedResource = &ListResource{}

type ListResource struct{}

func (r ListResource) ResourceFunc() *pluginsdk.Resource {
	return RegisterResource()
}

func (r ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = storageAccountResourceName
}

func (r ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	storageClient := storageclient.From(metadata.Client).ResourceManager
	client := storageClient.StorageAccounts

	var data sdk.DefaultListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	listResults := make([]storageaccounts.StorageAccount, 0)
	subscriptionID := metadata.SubscriptionId
	if data.SubscriptionId.ValueString() != "" {
		subscriptionID = data.SubscriptionId.ValueString()
	}

	switch {
	case data.ResourceGroupName.ValueString() != "":
		resourceGroupId := commonids.NewResourceGroupID(subscriptionID, data.ResourceGroupName.ValueString())
		resp, err := client.ListByResourceGroupComplete(ctx, resourceGroupId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, "listing "+storageAccountResourceName, err)
			return
		}

		listResults = resp.Items

	default:
		resp, err := client.ListComplete(ctx, commonids.NewSubscriptionID(subscriptionID))
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, "listing "+storageAccountResourceName, err)
			return
		}

		listResults = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) { //nolint:contextcheck // starts a new context on purpose: the results are read after List has returned
		// TODO - Do we need to handle limiting the results to ListRequest.Limit?
		variableTimeout := time.Duration(5*len(listResults)) * time.Minute
		ctx, cancel := context.WithTimeout(context.Background(), variableTimeout)
		defer cancel()
		for _, account := range listResults {
			result := request.NewListResult(ctx)
			result.DisplayName = pointer.From(account.Name)
			id, err := commonids.ParseStorageAccountID(*account.Id)
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Storage Account ID", err)
				return
			}

			saResource := RegisterResource()

			rd := saResource.Data(&terraform.InstanceState{})

			rd.SetId(id.ID())

			if err := resourceStorageAccountFlatten(ctx, rd, *id, pointer.To(account), metadata.Client, request.IncludeResource); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "encoding Resource data", err)
				return
			}

			sdk.EncodeListResult(ctx, rd, &result)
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
