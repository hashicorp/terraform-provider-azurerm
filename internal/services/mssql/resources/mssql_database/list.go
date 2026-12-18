// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_database

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/databases"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ListResource struct{}

type MssqlDatabaseListModel struct {
	MssqlServerId      types.String `tfsdk:"mssql_server_id"`
	MssqlElasticPoolId types.String `tfsdk:"mssql_elastic_pool_id"`
}

var _ sdk.FrameworkListWrappedResource = new(ListResource)

func (r ListResource) ResourceFunc() *pluginsdk.Resource {
	return RegisterResource()
}

func (r ListResource) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = `azurerm_mssql_database`
}

func (r ListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"mssql_server_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateSqlServerID,
					},
					stringvalidator.ExactlyOneOf(path.MatchRoot("mssql_server_id"), path.MatchRoot("mssql_elastic_pool_id")),
				},
			},
			"mssql_elastic_pool_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateSqlElasticPoolID,
					},
					stringvalidator.ExactlyOneOf(path.MatchRoot("mssql_server_id"), path.MatchRoot("mssql_elastic_pool_id")),
				},
			},
		},
	}
}

func (r ListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream, metadata sdk.ResourceMetadata) {
	client := mssqlclient.From(metadata.Client).DatabasesClient

	var data MssqlDatabaseListModel
	diags := request.Config.Get(ctx, &data)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	results := make([]databases.Database, 0)

	switch {
	case !data.MssqlServerId.IsNull():
		mssqlServerId, err := commonids.ParseSqlServerID(data.MssqlServerId.ValueString())
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("parsing Mssql Server ID for `%s`", "azurerm_mssql_database"), err)
			return
		}
		resp, err := client.ListByServerComplete(ctx, *mssqlServerId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", `azurerm_mssql_database`), err)
			return
		}
		results = resp.Items

	case !data.MssqlElasticPoolId.IsNull():
		mssqlElasticPoolId, err := commonids.ParseSqlElasticPoolID(data.MssqlElasticPoolId.ValueString())
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("parsing Mssql Elastic Pool ID for `%s`", "azurerm_mssql_database"), err)
			return
		}
		resp, err := client.ListByElasticPoolComplete(ctx, *mssqlElasticPoolId)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(stream, fmt.Sprintf("listing `%s`", `azurerm_mssql_database`), err)
			return
		}
		results = resp.Items
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, database := range results {
			// the default master database is special and will fail in the list function
			if pointer.From(database.Name) == "master" {
				continue
			}
			result := request.NewListResult(ctx)

			result.DisplayName = pointer.From(database.Name)

			rd := RegisterResource().Data(&terraform.InstanceState{})

			id, err := commonids.ParseSqlDatabaseID(pointer.From(database.Id))
			if err != nil {
				sdk.SetErrorDiagnosticAndPushListResult(result, push, "parsing Mssql Database ID", err)
				return
			}
			rd.SetId(id.ID())

			if err := resourceMssqlDatabaseSetFlatten(rd, id, &database, metadata.Client); err != nil { //nolint:contextcheck // the flatten makes its own context with the resource's read timeout
				sdk.SetErrorDiagnosticAndPushListResult(result, push, fmt.Sprintf("encoding `%s` resource data", `azurerm_mssql_database`), err)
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
