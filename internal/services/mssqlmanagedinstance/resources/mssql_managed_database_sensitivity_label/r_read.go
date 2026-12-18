// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabasesensitivitylabels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedDatabaseSensitivityLabelsClient

			id, err := manageddatabasesensitivitylabels.ParseSensitivityLabelSensitivityLabelSourceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}

			return r.flatten(metadata, id, resp.Model)
		},
	}
}

func (Resource) flatten(metadata sdk.ResourceMetaData, id *manageddatabasesensitivitylabels.SensitivityLabelSensitivityLabelSourceId, model *manageddatabasesensitivitylabels.SensitivityLabel) error {
	state := MssqlManagedDatabaseSensitivityLabelModel{
		ColumnName:        id.ColumnName,
		ManagedDatabaseId: commonids.NewSqlManagedInstanceDatabaseID(id.SubscriptionId, id.ResourceGroupName, id.ManagedInstanceName, id.DatabaseName).ID(),
		SchemaName:        id.SchemaName,
		TableName:         id.TableName,
	}

	if properties := model.Properties; properties != nil {
		state.InformationType = pointer.From(properties.InformationType)
		state.InformationTypeId = pointer.From(properties.InformationTypeId)
		state.LabelId = pointer.From(properties.LabelId)
		state.LabelName = pointer.From(properties.LabelName)

		if properties.Rank != nil && *properties.Rank != manageddatabasesensitivitylabels.SensitivityLabelRankNone {
			state.Rank = pointer.FromEnum(properties.Rank)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
