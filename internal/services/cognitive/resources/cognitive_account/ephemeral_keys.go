// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/cognitiveservicesaccounts"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
)

var _ sdk.EphemeralResource = &CognitiveAccountKeysEphemeralResource{}

func NewCognitiveAccountKeysEphemeralResource() ephemeral.EphemeralResource {
	return &CognitiveAccountKeysEphemeralResource{}
}

type CognitiveAccountKeysEphemeralResource struct {
	sdk.EphemeralResourceMetadata
}

type CognitiveAccountKeysEphemeralResourceModel struct {
	CognitiveAccountID types.String `tfsdk:"cognitive_account_id"`
	PrimaryAccessKey   types.String `tfsdk:"primary_access_key"`
	SecondaryAccessKey types.String `tfsdk:"secondary_access_key"`
}

func (e *CognitiveAccountKeysEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_cognitive_account_keys"
}

func (e *CognitiveAccountKeysEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	e.Defaults(req, resp)
}

func (e *CognitiveAccountKeysEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"cognitive_account_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: cognitiveservicesaccounts.ValidateAccountID,
					},
				},
			},

			"primary_access_key": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},

			"secondary_access_key": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func (e *CognitiveAccountKeysEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	client := cognitiveclient.From(e.Client).AccountsClient
	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	var data CognitiveAccountKeysEphemeralResourceModel

	if ok := e.DecodeOpen(ctx, req, resp, &data); !ok {
		return
	}

	id, err := cognitiveservicesaccounts.ParseAccountID(data.CognitiveAccountID.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}

	keys, err := client.AccountsListKeys(ctx, *id)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("listing the Keys for %s", id), err)
		return
	}

	if model := keys.Model; model != nil {
		data.PrimaryAccessKey = types.StringValue(pointer.From(model.Key1))
		data.SecondaryAccessKey = types.StringValue(pointer.From(model.Key2))
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
