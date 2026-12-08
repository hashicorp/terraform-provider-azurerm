// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_gate_approve

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/gates"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
)

type (
	Action struct{ sdk.ActionMetadata }
	Model  struct {
		GateId types.String `tfsdk:"gate_id"`
	}
)

var _ sdk.Action = &Action{}

func RegisterAction() action.Action { return &Action{} }

func (*Action) Metadata(_ context.Context, _ action.MetadataRequest, response *action.MetadataResponse) {
	response.TypeName = "azurerm_kubernetes_fleet_gate_approve"
}

func (*Action) Schema(_ context.Context, _ action.SchemaRequest, response *action.SchemaResponse) {
	response.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"gate_id": schema.StringAttribute{
			Description:         "The ID of the pending Fleet approval gate.",
			MarkdownDescription: "The ID of the pending Fleet approval gate.",
			Required:            true,
			Validators:          []validator.String{typehelpers.WrappedStringValidator{Func: gates.ValidateGateID}},
		},
	}}
}

func (a *Action) Configure(ctx context.Context, request action.ConfigureRequest, response *action.ConfigureResponse) {
	a.Defaults(ctx, request, response)
}

func (a *Action) Invoke(ctx context.Context, request action.InvokeRequest, response *action.InvokeResponse) {
	var model Model
	response.Diagnostics.Append(request.Config.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	id, err := gates.ParseGateID(model.GateId.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(response, "parsing Fleet gate ID", err)
		return
	}
	client := containersclient.From(a.Client).FleetGatesClient
	result, err := client.Get(ctx, *id)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(response, "retrieving Fleet gate", fmt.Errorf("retrieving %s: %+v", *id, err))
		return
	}
	if result.Model == nil || result.Model.Properties == nil {
		sdk.SetResponseErrorDiagnostic(response, "retrieving Fleet gate", fmt.Errorf("%s: model or properties was nil", *id))
		return
	}
	props := result.Model.Properties
	shouldApprove, err := gateNeedsApproval(props.GateType, props.State)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(response, "approving Fleet gate", fmt.Errorf("%s: %w", *id, err))
		return
	}
	if !shouldApprove {
		response.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("%s is already completed", *id)})
		return
	}
	if result.Model.ETag == nil || *result.Model.ETag == "" {
		sdk.SetResponseErrorDiagnostic(response, "approving Fleet gate", fmt.Errorf("%s: no ETag was returned; cannot safely approve a gate without concurrency protection", *id))
		return
	}
	payload := gates.GatePatch{Properties: &gates.GatePatchProperties{State: pointer.To(gates.GateStateCompleted)}}
	options := gates.DefaultUpdateOperationOptions()
	options.IfMatch = result.Model.ETag
	response.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("approving %s", *id)})
	if err := client.UpdateThenPoll(ctx, *id, payload, options); err != nil {
		sdk.SetResponseErrorDiagnostic(response, "approving Fleet gate", fmt.Errorf("approving %s: %+v", *id, err))
		return
	}
	response.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("approved %s", *id)})
}

func gateNeedsApproval(gateType gates.GateType, state gates.GateState) (bool, error) {
	if gateType != gates.GateTypeApproval {
		return false, fmt.Errorf("gate type %q is not an approval gate", gateType)
	}
	switch state {
	case gates.GateStatePending:
		return true, nil
	case gates.GateStateCompleted:
		return false, nil
	default:
		return false, fmt.Errorf("gate is in state %q, not Pending", state)
	}
}
