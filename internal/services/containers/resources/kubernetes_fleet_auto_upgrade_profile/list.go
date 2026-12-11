// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/autoupgradeprofiles"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ListResource struct{}

type listModel struct {
	FleetId types.String `tfsdk:"kubernetes_fleet_manager_id"`
}

var _ sdk.FrameworkListWrappedResourceWithConfig = ListResource{}

func (ListResource) ResourceFunc() *pluginsdk.Resource { return sdk.WrappedResource(Resource{}) }

func (ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = Resource{}.ResourceType()
}

func (ListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"kubernetes_fleet_manager_id": schema.StringAttribute{
			Required:   true,
			Validators: []validator.String{typehelpers.WrappedStringValidator{Func: commonids.ValidateKubernetesFleetID}},
		},
	}}
}

func (ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	deadline, ok := ctx.Deadline()
	if !ok {
		sdk.SetResponseErrorDiagnostic(stream, "internal-error", "context had no deadline")
		return
	}

	var config listModel
	if diags := request.Config.Get(ctx, &config); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}
	fleet, err := autoupgradeprofiles.ParseFleetID(config.FleetId.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(stream, "parsing Fleet ID", err)
		return
	}
	client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient
	result, err := client.ListByFleetComplete(ctx, *fleet, autoupgradeprofiles.DefaultListByFleetOperationOptions())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(stream, "listing Fleet auto upgrade profiles", err)
		return
	}
	stream.Results = func(push func(list.ListResult) bool) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()

		for _, item := range result.Items {
			entry := request.NewListResult(ctx)
			entry.DisplayName = pointer.From(item.Name)
			id, err := autoupgradeprofiles.ParseAutoUpgradeProfileIDInsensitively(pointer.From(item.Id))
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(entry, push, "parsing auto upgrade profile ID", err)
				return
			}
			if item.Properties == nil {
				sdk.SetErrorDiagnosticAndPushListResult(entry, push, "reading auto upgrade profile", fmt.Errorf("%s: properties was nil", *id))
				return
			}
			rmd := sdk.NewResourceMetaData(metadata.Client, Resource{})
			rmd.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(rmd.ResourceData, id); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(entry, push, "setting auto upgrade profile identity", err)
				return
			}
			model := flatten(*id, item.Properties)
			if err := rmd.Encode(&model); err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(entry, push, "encoding auto upgrade profile", err)
				return
			}
			sdk.EncodeListResult(ctx, rmd.ResourceData, &entry)
			if entry.Diagnostics.HasError() {
				push(entry)
				return
			}
			if !push(entry) {
				return
			}
		}
	}
}
