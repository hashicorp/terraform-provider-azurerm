// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabasesensitivitylabels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlmanagedinstanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssqlmanagedinstance/client"
)

func (Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlmanagedinstanceclient.From(metadata.Client).ManagedDatabaseSensitivityLabelsClient

			id, err := manageddatabasesensitivitylabels.ParseSensitivityLabelSensitivityLabelSourceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			columnId := manageddatabasesensitivitylabels.NewTableColumnID(
				id.SubscriptionId,
				id.ResourceGroupName,
				id.ManagedInstanceName,
				id.DatabaseName,
				id.SchemaName,
				id.TableName,
				id.ColumnName,
			)

			if resp, err := client.Delete(ctx, columnId); err != nil && !response.WasNotFound(resp.HttpResponse) {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}
