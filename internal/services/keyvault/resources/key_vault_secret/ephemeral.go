// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_secret

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/data-plane/keyvault/7-4/secrets"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.EphemeralResource = &KeyVaultSecretEphemeralResource{}

func NewKeyVaultSecretEphemeralResource() ephemeral.EphemeralResource {
	return &KeyVaultSecretEphemeralResource{}
}

type KeyVaultSecretEphemeralResource struct {
	sdk.EphemeralResourceMetadata
}

type KeyVaultSecretEphemeralResourceModel struct {
	Name                  types.String `tfsdk:"name"`
	KeyVaultID            types.String `tfsdk:"key_vault_id"`
	Version               types.String `tfsdk:"version"`
	ExpirationDate        types.String `tfsdk:"expiration_date"`
	NotBeforeDate         types.String `tfsdk:"not_before_date"`
	Value                 types.String `tfsdk:"value"`
	ID                    types.String `tfsdk:"id"`
	VersionlessID         types.String `tfsdk:"versionless_id"`
	ResourceID            types.String `tfsdk:"resource_id"`
	ResourceVersionlessID types.String `tfsdk:"resource_versionless_id"`
}

func (e *KeyVaultSecretEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_key_vault_secret"
}

func (e *KeyVaultSecretEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	e.Defaults(req, resp)
}

func (e *KeyVaultSecretEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.StringIsNotEmpty,
					},
				},
			},

			"key_vault_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateKeyVaultID,
					},
				},
			},

			"version": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.StringIsNotEmpty,
					},
				},
			},

			"expiration_date": schema.StringAttribute{
				Computed: true,
			},

			"not_before_date": schema.StringAttribute{
				Computed: true,
			},

			"value": schema.StringAttribute{
				Computed: true,
			},

			"id": schema.StringAttribute{
				Computed: true,
			},

			"versionless_id": schema.StringAttribute{
				Computed: true,
			},

			"resource_id": schema.StringAttribute{
				Computed: true,
			},

			"resource_versionless_id": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (e *KeyVaultSecretEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	keyVaultsClient := keyvaultclient.From(e.Client)
	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	var data KeyVaultSecretEphemeralResourceModel

	if ok := e.DecodeOpen(ctx, req, resp, &data); !ok {
		return
	}

	keyVaultID, err := commonids.ParseKeyVaultID(data.KeyVaultID.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}

	keyVaultBaseUri, err := keyVaultsClient.BaseUriForKeyVault(ctx, *keyVaultID)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("looking up base uri for secret %q in %s", data.Name.ValueString(), keyVaultID), err)
		return
	}

	client := keyvaultclient.From(e.Client).DataPlaneKeyVaultClient.Secrets.Clone(*keyVaultBaseUri)
	secretVersionId := secrets.NewSecretversionID(*keyVaultBaseUri, data.Name.ValueString(), data.Version.ValueString())

	getResp, err := client.GetSecret(ctx, secretVersionId)
	if err != nil {
		if response.WasNotFound(getResp.HttpResponse) {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("secret %s does not exist in %s", data.Name.ValueString(), keyVaultID), err)
			return
		}
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving secret %q from %s", data.Name.ValueString(), keyVaultID), err)
		return
	}

	if getResp.Model == nil || getResp.Model.Id == nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving secret %q", data.Name.ValueString()), errors.New("unable to determine secret ID"))
		return
	}

	data.Value = types.StringValue(pointer.From(getResp.Model.Value))

	id, err := keyvault.ParseNestedItemID(pointer.From(getResp.Model.Id), keyvault.VersionTypeVersioned, keyvault.NestedItemTypeSecret)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}

	data.Version = types.StringValue(id.Version)
	data.ID = types.StringValue(id.ID())
	data.VersionlessID = types.StringValue(id.VersionlessID())
	data.ResourceID = types.StringValue(parse.NewSecretID(keyVaultID.SubscriptionId, keyVaultID.ResourceGroupName, keyVaultID.VaultName, id.Name, id.Version).ID())
	data.ResourceVersionlessID = types.StringValue(parse.NewSecretVersionlessID(keyVaultID.SubscriptionId, keyVaultID.ResourceGroupName, keyVaultID.VaultName, id.Name).ID())

	if attributes := getResp.Model.Attributes; attributes != nil {
		if expirationDate := attributes.Exp; expirationDate != nil {
			data.ExpirationDate = types.StringValue(time.Unix(*expirationDate, 0).UTC().Format(time.RFC3339))
		}

		if notBeforeDate := attributes.Nbf; notBeforeDate != nil {
			data.NotBeforeDate = types.StringValue(time.Unix(*notBeforeDate, 0).UTC().Format(time.RFC3339))
		}
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
