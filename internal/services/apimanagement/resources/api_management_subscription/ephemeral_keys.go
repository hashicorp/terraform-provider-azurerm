// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_subscription

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/subscription"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
)

var _ sdk.EphemeralResource = &ApiManagementSubscriptionKeysEphemeralResource{}

func NewApiManagementSubscriptionKeysEphemeralResource() ephemeral.EphemeralResource {
	return &ApiManagementSubscriptionKeysEphemeralResource{}
}

type ApiManagementSubscriptionKeysEphemeralResource struct {
	sdk.EphemeralResourceMetadata
}

type ApiManagementSubscriptionKeysEphemeralResourceModel struct {
	ApiManagementSubscriptionID types.String `tfsdk:"api_management_subscription_id"`
	PrimaryKey                  types.String `tfsdk:"primary_key"`
	SecondaryKey                types.String `tfsdk:"secondary_key"`
}

func (e *ApiManagementSubscriptionKeysEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_api_management_subscription_keys"
}

func (e *ApiManagementSubscriptionKeysEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	e.Defaults(req, resp)
}

func (e *ApiManagementSubscriptionKeysEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_management_subscription_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: subscription.ValidateSubscriptions2ID,
					},
				},
			},

			"primary_key": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},

			"secondary_key": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func (e *ApiManagementSubscriptionKeysEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	client := apimanagementclient.From(e.Client).SubscriptionsClient
	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	var data ApiManagementSubscriptionKeysEphemeralResourceModel

	if ok := e.DecodeOpen(ctx, req, resp, &data); !ok {
		return
	}

	id, err := subscription.ParseSubscriptions2ID(data.ApiManagementSubscriptionID.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}

	keys, err := client.ListSecrets(ctx, *id)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("listing the Keys for %s", id), err)
		return
	}

	if model := keys.Model; model != nil {
		data.PrimaryKey = types.StringValue(pointer.From(model.PrimaryKey))
		data.SecondaryKey = types.StringValue(pointer.From(model.SecondaryKey))
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
