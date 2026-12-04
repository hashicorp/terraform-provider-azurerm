// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nat_gateway_public_ip_association

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/natgateways"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type (
	ListResource                           struct{}
	NatGatewayPublicIpAssociationListModel struct {
		NatGatewayId      types.String `tfsdk:"nat_gateway_id"`
		ResourceGroupName types.String `tfsdk:"resource_group_name"`
		SubscriptionId    types.String `tfsdk:"subscription_id"`
	}
)

var (
	_ sdk.FrameworkListWrappedResource           = ListResource{}
	_ sdk.FrameworkListWrappedResourceWithConfig = ListResource{}
)

func (r ListResource) ResourceFunc() *pluginsdk.Resource {
	return RegisterResource()
}

func (r ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = natGatewayPublicIPAssociationResourceName
}

func (r ListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"subscription_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.IsUUID,
					},
					stringvalidator.ConflictsWith(path.MatchRoot("nat_gateway_id")),
				},
			},
			"resource_group_name": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: resourcegroups.ValidateName,
					},
					stringvalidator.ConflictsWith(path.MatchRoot("nat_gateway_id")),
				},
			},
			"nat_gateway_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: natgateways.ValidateNatGatewayID,
					},
					stringvalidator.ConflictsWith(path.MatchRoot("resource_group_name"), path.MatchRoot("subscription_id")),
				},
			},
		},
	}
}

func (r ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	client := networkclient.From(metadata).NatGateways

	var data NatGatewayPublicIpAssociationListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	var gateways []natgateways.NatGateway

	subscriptionID := metadata.SubscriptionId
	if !data.SubscriptionId.IsNull() {
		subscriptionID = data.SubscriptionId.ValueString()
	}

	switch {
	case !data.NatGatewayId.IsNull():
		natGatewayId, err := natgateways.ParseNatGatewayID(data.NatGatewayId.ValueString())
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, "parsing `nat_gateway_id`", err)
			return
		}

		natGateway, err := client.Get(ctx, *natGatewayId, natgateways.DefaultGetOperationOptions())
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("retrieving %s", natGatewayId), err)
			return
		}

		if natGateway.Model != nil {
			gateways = append(gateways, *natGateway.Model)
		}

	case !data.ResourceGroupName.IsNull():
		rgId := commonids.NewResourceGroupID(subscriptionID, data.ResourceGroupName.ValueString())
		resp, err := client.ListComplete(ctx, rgId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing NAT Gateways in %s", rgId), err)
			return
		}

		gateways = resp.Items

	default:
		subId := commonids.NewSubscriptionID(subscriptionID)
		resp, err := client.ListAllComplete(ctx, subId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing NAT Gateways in %s", subId), err)
			return
		}

		gateways = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, gateway := range gateways {
			if gateway.Id == nil || gateway.Properties == nil {
				continue
			}

			gatewayId, err := natgateways.ParseNatGatewayIDInsensitively(pointer.From(gateway.Id))
			if err != nil {
				result := request.NewListResult(ctx)
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing NAT Gateway ID", err)
				return
			}

			var publicIpAddresses []natgateways.SubResource
			publicIpAddresses = append(publicIpAddresses, pointer.From(gateway.Properties.PublicIPAddresses)...)
			publicIpAddresses = append(publicIpAddresses, pointer.From(gateway.Properties.PublicIPAddressesV6)...)

			for _, publicIPAddress := range publicIpAddresses {
				rawPublicIPId := pointer.From(publicIPAddress.Id)
				publicIpId, err := commonids.ParsePublicIPAddressIDInsensitively(rawPublicIPId)
				if err != nil {
					result := request.NewListResult(ctx)
					sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Public IP Address ID", err)
					return
				}

				id := commonids.NewCompositeResourceID(gatewayId, publicIpId)

				result := request.NewListResult(ctx)
				result.DisplayName = fmt.Sprintf("%s - %s", gatewayId.NatGatewayName, publicIpId.PublicIPAddressesName)

				rd := RegisterResource().Data(&terraform.InstanceState{})
				rd.SetId(id.ID())

				if err := resourceNATGatewayPublicIpAssociationFlatten(rd, &id); err != nil {
					sdk.SetErrorDiagnosticAndPushListResult(result, push, fmt.Sprintf("encoding `%s` resource data", natGatewayPublicIPAssociationResourceName), err)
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
}
