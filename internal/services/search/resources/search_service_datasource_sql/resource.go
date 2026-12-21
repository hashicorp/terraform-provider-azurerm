// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service_datasource_sql

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/go-azure-sdk/data-plane/search/2025-09-01/datasources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate        = Resource{}
	_ sdk.ResourceWithCustomizeDiff = Resource{}
)

func (r Resource) ResourceType() string {
	return "azurerm_search_service_datasource_sql"
}

func (r Resource) Description() string {
	return "Manages a Search Service SQL Data Source."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return datasources.ValidateDatasourceID
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			_, trackingEnabled := metadata.ResourceDiff.GetOk("sql_integrated_change_tracking_enabled")
			_, highWaterMarkSet := metadata.ResourceDiff.GetOk("high_water_mark_column_name")
			if trackingEnabled && highWaterMarkSet {
				return errors.New("`high_water_mark_column_name` cannot be set when `sql_integrated_change_tracking_enabled` is `true`")
			}

			return nil
		},
	}
}
