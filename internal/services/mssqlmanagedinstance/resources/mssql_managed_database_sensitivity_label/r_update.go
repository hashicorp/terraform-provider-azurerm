// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabasesensitivitylabels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
)

func (Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedDatabaseSensitivityLabelsClient

			id, err := manageddatabasesensitivitylabels.ParseSensitivityLabelSensitivityLabelSourceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config MssqlManagedDatabaseSensitivityLabelModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if existing.Model == nil || existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `model` or `properties` was nil", id)
			}

			properties := existing.Model.Properties

			if metadata.ResourceData.HasChange("information_type") {
				properties.InformationType = pointer.ToOrNil(config.InformationType)
			}

			if metadata.ResourceData.HasChange("information_type_id") {
				properties.InformationTypeId = pointer.ToOrNil(config.InformationTypeId)
			}

			if metadata.ResourceData.HasChange("label_id") {
				properties.LabelId = pointer.ToOrNil(config.LabelId)
			}

			if metadata.ResourceData.HasChange("label_name") {
				properties.LabelName = pointer.ToOrNil(config.LabelName)
			}

			if metadata.ResourceData.HasChange("rank") {
				rank := pointer.To(manageddatabasesensitivitylabels.SensitivityLabelRankNone)
				if config.Rank != "" {
					rank = pointer.ToEnum[manageddatabasesensitivitylabels.SensitivityLabelRank](config.Rank)
				}

				properties.Rank = rank
			}

			properties.ClientClassificationSource = pointer.To(manageddatabasesensitivitylabels.ClientClassificationSourceNative)
			properties.ColumnName = nil
			properties.IsDisabled = nil
			properties.SchemaName = nil
			properties.TableName = nil

			columnId := manageddatabasesensitivitylabels.NewTableColumnID(
				id.SubscriptionId,
				id.ResourceGroupName,
				id.ManagedInstanceName,
				id.DatabaseName,
				id.SchemaName,
				id.TableName,
				id.ColumnName,
			)

			if _, err := client.CreateOrUpdate(ctx, columnId, manageddatabasesensitivitylabels.SensitivityLabel{Properties: properties}); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
