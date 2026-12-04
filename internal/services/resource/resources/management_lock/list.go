// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package management_lock

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2020-05-01/managementlocks"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type ListResource struct{}

type ManagementLockListModel struct {
	Scope             types.String `tfsdk:"scope"`
	SubscriptionId    types.String `tfsdk:"subscription_id"`
	ResourceGroupName types.String `tfsdk:"resource_group_name"`
	ResourceId        types.String `tfsdk:"resource_id"`
}

var (
	_ sdk.FrameworkListWrappedResource           = ListResource{}
	_ sdk.FrameworkListWrappedResourceWithConfig = ListResource{}
)

func (ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = azureManagementLockResourceName
}

func (ListResource) ResourceFunc() *pluginsdk.Resource {
	return RegisterResource()
}

func (ListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"subscription_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.Any(validation.IsUUID, commonids.ValidateSubscriptionID),
					},
					stringvalidator.ConflictsWith(
						path.MatchRoot("resource_group_name"),
						path.MatchRoot("resource_id"),
						path.MatchRoot("scope"),
					),
				},
			},
			"resource_group_name": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: resourcegroups.ValidateName,
					},
					stringvalidator.ConflictsWith(
						path.MatchRoot("subscription_id"),
						path.MatchRoot("resource_id"),
						path.MatchRoot("scope"),
					),
				},
			},
			"resource_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateScopeID,
					},
					stringvalidator.ConflictsWith(
						path.MatchRoot("subscription_id"),
						path.MatchRoot("resource_group_name"),
						path.MatchRoot("scope"),
					),
				},
			},
			"scope": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateScopeID,
					},
					stringvalidator.ConflictsWith(
						path.MatchRoot("subscription_id"),
						path.MatchRoot("resource_group_name"),
						path.MatchRoot("resource_id"),
					),
				},
			},
		},
	}
}

func (ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	client := resourceclient.From(metadata).LocksClient

	var data ManagementLockListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	var items []managementlocks.ManagementLockObject

	switch {
	case !data.Scope.IsNull():
		scope := data.Scope.ValueString()
		scopeId := commonids.NewScopeID(scope)
		resp, err := client.ListByScopeComplete(ctx, scopeId, managementlocks.ListByScopeOperationOptions{})
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing management locks in scope `%s`", scope), err)
			return
		}
		items = resp.Items

	case !data.ResourceId.IsNull():
		resourceId := data.ResourceId.ValueString()
		resScopeId := commonids.NewScopeID(resourceId)
		resp, err := client.ListAtResourceLevelComplete(ctx, resScopeId, managementlocks.ListAtResourceLevelOperationOptions{})
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing management locks at resource `%s`", resourceId), err)
			return
		}
		items = resp.Items

	case !data.ResourceGroupName.IsNull():
		rgName := data.ResourceGroupName.ValueString()
		rgId := commonids.NewResourceGroupID(metadata.SubscriptionId, rgName)
		resp, err := client.ListAtResourceGroupLevelComplete(ctx, rgId, managementlocks.ListAtResourceGroupLevelOperationOptions{})
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing management locks in resource group `%s`", rgName), err)
			return
		}
		items = resp.Items

	default:
		subInput := metadata.SubscriptionId
		if !data.SubscriptionId.IsNull() {
			subInput = data.SubscriptionId.ValueString()
			if parsed, err := commonids.ParseSubscriptionID(subInput); err == nil {
				subInput = parsed.SubscriptionId
			}
		}
		subId := commonids.NewSubscriptionID(subInput)
		resp, err := client.ListAtSubscriptionLevelComplete(ctx, subId, managementlocks.ListAtSubscriptionLevelOperationOptions{})
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing management locks at subscription `%s`", subId), err)
			return
		}
		items = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, item := range items {
			result := request.NewListResult(ctx)
			result.DisplayName = pointer.From(item.Name)

			rawId := pointer.From(item.Id)
			if !strings.HasPrefix(rawId, "/") {
				rawId = "/" + rawId
			}

			id, err := managementlocks.ParseScopedLockIDInsensitively(rawId)
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Management Lock ID", err)
				return
			}

			rd := RegisterResource().Data(&terraform.InstanceState{})
			rd.SetId(id.ID())

			if err := resourceManagementLockFlatten(rd, id, &item); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, fmt.Sprintf("setting resource data for `%s`", azureManagementLockResourceName), err)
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
