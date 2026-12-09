// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/servertrustgroups"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type ListResource struct{}

type MsSqlManagedInstanceServerTrustGroupListModel struct {
	Location          types.String `tfsdk:"location"`
	ManagedInstanceId types.String `tfsdk:"managed_instance_id"`
	ResourceGroupName types.String `tfsdk:"resource_group_name"`
	SubscriptionId    types.String `tfsdk:"subscription_id"`
}

var _ sdk.FrameworkListWrappedResource = new(ListResource)

func (ListResource) ResourceFunc() *pluginsdk.Resource {
	return sdk.WrappedResource(Resource{})
}

func (ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = Resource{}.ResourceType()
}

func (ListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"location": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: location.EnhancedValidate,
					},
					stringvalidator.AlsoRequires(path.MatchRoot("resource_group_name")),
					stringvalidator.ConflictsWith(path.MatchRoot("managed_instance_id")),
					stringvalidator.ExactlyOneOf(path.MatchRoot("location"), path.MatchRoot("managed_instance_id")),
				},
			},
			"managed_instance_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateSqlManagedInstanceID,
					},
					stringvalidator.ConflictsWith(
						path.MatchRoot("location"),
						path.MatchRoot("resource_group_name"),
						path.MatchRoot("subscription_id"),
					),
					stringvalidator.ExactlyOneOf(path.MatchRoot("location"), path.MatchRoot("managed_instance_id")),
				},
			},
			"resource_group_name": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: resourcegroups.ValidateName,
					},
					stringvalidator.AlsoRequires(path.MatchRoot("location")),
					stringvalidator.ConflictsWith(path.MatchRoot("managed_instance_id")),
				},
			},
			"subscription_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.IsUUID,
					},
					stringvalidator.ConflictsWith(path.MatchRoot("managed_instance_id")),
				},
			},
		},
	}
}

func (ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	client := mssqlmanagedinstanceclient.From(metadata.Client).ServerTrustGroupsClient

	var data MsSqlManagedInstanceServerTrustGroupListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	results := make([]servertrustgroups.ServerTrustGroup, 0)

	subscriptionId := account.From(metadata.Client).SubscriptionId
	if !data.SubscriptionId.IsNull() {
		subscriptionId = data.SubscriptionId.ValueString()
	}

	r := Resource{}

	switch {
	case !data.ManagedInstanceId.IsNull():
		managedInstanceId, err := commonids.ParseSqlManagedInstanceID(data.ManagedInstanceId.ValueString())
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("parsing Managed Instance ID for `%s`", r.ResourceType()), err)
			return
		}

		resp, err := client.ListByInstanceComplete(ctx, *managedInstanceId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", r.ResourceType()), err)
			return
		}

		results = resp.Items

	case !data.ResourceGroupName.IsNull() && !data.Location.IsNull():
		providerLocationId := servertrustgroups.NewProviderLocationID(
			subscriptionId,
			data.ResourceGroupName.ValueString(),
			location.Normalize(data.Location.ValueString()),
		)

		resp, err := client.ListByLocationComplete(ctx, providerLocationId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", r.ResourceType()), err)
			return
		}

		results = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, item := range results {
			result := request.NewListResult(ctx)
			result.DisplayName = pointer.From(item.Name)

			id, err := servertrustgroups.ParseServerTrustGroupIDInsensitively(pointer.From(item.Id))
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Server Trust Group ID", err)
				return
			}

			id.LocationName = location.Normalize(id.LocationName)

			rmd := sdk.NewResourceMetaData(metadata.Client, r)
			rmd.SetID(id)

			if err := r.flatten(rmd, id, &item); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, fmt.Sprintf("encoding `%s` resource data", r.ResourceType()), err)
				return
			}

			sdk.EncodeListResult(ctx, rmd.ResourceData, &result)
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
