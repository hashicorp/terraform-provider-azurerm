// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_workspace_approve_private_endpoint_connection

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/monitor/2023-04-03/azuremonitorworkspaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/privateendpoints"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/azuresdkhacks"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
)

const defaultApprovalDescription = "Approved by Terraform"

type Action struct {
	sdk.ActionMetadata
}

var _ sdk.Action = &Action{}

func RegisterAction() action.Action {
	return &Action{}
}

type MonitorWorkspaceApprovePrivateEndpointConnectionActionModel struct {
	MonitorWorkspaceId types.String `tfsdk:"monitor_workspace_id"`
	PrivateEndpointId  types.String `tfsdk:"private_endpoint_id"`
	Description        types.String `tfsdk:"description"`
}

func (a *Action) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"monitor_workspace_id": schema.StringAttribute{
				Description:         "The ID of the Azure Monitor Workspace that owns the private endpoint connection.",
				MarkdownDescription: "The ID of the Azure Monitor Workspace that owns the private endpoint connection.",
				Required:            true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: azuremonitorworkspaces.ValidateAccountID,
					},
				},
			},

			"private_endpoint_id": schema.StringAttribute{
				Description:         "The ID of the Private Endpoint whose connection to the Azure Monitor Workspace should be approved.",
				MarkdownDescription: "The ID of the Private Endpoint whose connection to the Azure Monitor Workspace should be approved.",
				Required:            true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: privateendpoints.ValidatePrivateEndpointID,
					},
				},
			},

			"description": schema.StringAttribute{
				Description:         "The message recorded against the approval. Defaults to `" + defaultApprovalDescription + "`.",
				MarkdownDescription: "The message recorded against the approval. Defaults to `" + defaultApprovalDescription + "`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
		},
	}
}

func (a *Action) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "azurerm_monitor_workspace_approve_private_endpoint_connection"
}

func (a *Action) Invoke(ctx context.Context, request action.InvokeRequest, resp *action.InvokeResponse) {
	model := MonitorWorkspaceApprovePrivateEndpointConnectionActionModel{}
	resp.Diagnostics.Append(request.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	workspaceId, err := azuremonitorworkspaces.ParseAccountID(model.MonitorWorkspaceId.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "parsing Azure Monitor Workspace id", err)
		return
	}

	privateEndpointId := model.PrivateEndpointId.ValueString()
	description := defaultApprovalDescription
	if !model.Description.IsNull() && !model.Description.IsUnknown() {
		description = model.Description.ValueString()
	}

	workspaces := monitorclient.From(a.Client).WorkspacesClient

	// The connections are read at invocation time rather than taken from Terraform state, so that a connection
	// created earlier in the same apply is found.
	existing, err := workspaces.Get(ctx, *workspaceId)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "retrieving Azure Monitor Workspace", fmt.Errorf("retrieving %s: %+v", workspaceId, err))
		return
	}

	connection := findConnection(existing.Model, privateEndpointId)
	if connection == nil || connection.Name == nil || connection.Properties == nil {
		sdk.SetResponseErrorDiagnostic(resp, "finding private endpoint connection", fmt.Sprintf("%s has no private endpoint connection from %q", workspaceId, privateEndpointId))
		return
	}

	status := pointer.From(connection.Properties.PrivateLinkServiceConnectionState.Status)
	switch {
	case strings.EqualFold(string(status), string(azuremonitorworkspaces.PrivateEndpointServiceConnectionStatusApproved)):
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("the connection from %q to %s is already approved", privateEndpointId, workspaceId),
		})
		return

	case !strings.EqualFold(string(status), string(azuremonitorworkspaces.PrivateEndpointServiceConnectionStatusPending)):
		// The service only accepts a change of state for a connection that is Pending.
		sdk.SetResponseErrorDiagnostic(resp, "approving private endpoint connection", fmt.Sprintf("the connection from %q to %s is %q and can only be approved while it is %q", privateEndpointId, workspaceId, status, azuremonitorworkspaces.PrivateEndpointServiceConnectionStatusPending))
		return
	}

	resp.SendProgress(action.InvokeProgressEvent{
		Message: fmt.Sprintf("approving the connection from %q to %s", privateEndpointId, workspaceId),
	})

	update := azuremonitorworkspaces.PrivateEndpointConnection{
		Properties: &azuremonitorworkspaces.PrivateEndpointConnectionProperties{
			PrivateLinkServiceConnectionState: azuremonitorworkspaces.PrivateLinkServiceConnectionState{
				Status:      pointer.To(azuremonitorworkspaces.PrivateEndpointServiceConnectionStatusApproved),
				Description: pointer.To(description),
			},
		},
	}

	connections := azuresdkhacks.NewPrivateEndpointConnectionsClient(workspaces)
	if _, err := connections.Update(ctx, *workspaceId, *connection.Name, update); err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "approving private endpoint connection", fmt.Errorf("approving the connection from %q to %s: %+v", privateEndpointId, workspaceId, err))
		return
	}

	resp.SendProgress(action.InvokeProgressEvent{
		Message: fmt.Sprintf("approved the connection from %q to %s", privateEndpointId, workspaceId),
	})
}

func (a *Action) Configure(ctx context.Context, request action.ConfigureRequest, resp *action.ConfigureResponse) {
	a.Defaults(ctx, request, resp)
}

func findConnection(workspace *azuremonitorworkspaces.AzureMonitorWorkspaceResource, privateEndpointId string) *azuremonitorworkspaces.PrivateEndpointConnection {
	if workspace == nil || workspace.Properties == nil || workspace.Properties.PrivateEndpointConnections == nil {
		return nil
	}

	for _, item := range *workspace.Properties.PrivateEndpointConnections {
		if item.Properties == nil || item.Properties.PrivateEndpoint == nil {
			continue
		}

		if strings.EqualFold(pointer.From(item.Properties.PrivateEndpoint.Id), privateEndpointId) {
			return &item
		}
	}

	return nil
}
