// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service_datasource_sql

import (
	"regexp"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/search/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/search/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Search Service SQL Data Source.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,126}[a-z0-9]$`),
				"The `name` must be 2-128 characters, start and end with an alphanumeric character, and contain only lowercase letters, digits, or dashes",
			),
		},

		"search_service_endpoint": {
			Description:  "The endpoint of the Search Service in which this SQL Data Source should be created.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SearchServiceEndpoint,
		},

		"table_or_view_name": {
			Description: "The name of the Azure SQL table or view from which to read data.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9_.\-\[\]]+$`),
				"The `table_or_view_name` must contain only letters, numbers, underscores, dots, dashes, and square brackets",
			),
		},

		"connection_string_wo": {
			Description:  "The connection string to the Azure SQL Database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			WriteOnly:    true,
			ValidateFunc: validate.SearchDatasourceSqlConnectionString,
		},

		"connection_string_wo_version": {
			Description:  "An integer value used to trigger an update for `connection_string_wo`.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ValidateFunc: validation.IntAtLeast(1),
		},

		"description": {
			Description:  "A description for this Search Service SQL Data Source.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"encryption_key": schema.SearchDatasourceEncryptionKeySchema(),

		"high_water_mark_column_name": {
			Description:   "The name of the high water mark column used for change detection.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  validation.StringIsNotEmpty,
			ConflictsWith: []string{"sql_integrated_change_tracking_enabled"},
		},

		"soft_delete_column_name": {
			Description:   "The name of the column that indicates soft deletion of a row.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  validation.StringIsNotEmpty,
			ConflictsWith: []string{"sql_integrated_change_tracking_enabled"},
		},

		"soft_delete_marker_value": {
			Description:  "The value in the `soft_delete_column_name` column that indicates a soft-deleted row.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			RequiredWith: []string{"soft_delete_column_name"},
		},

		"sql_integrated_change_tracking_enabled": {
			Description:   "Whether SQL integrated change tracking is enabled for change detection.",
			Type:          pluginsdk.TypeBool,
			Optional:      true,
			ConflictsWith: []string{"high_water_mark_column_name", "soft_delete_column_name"},
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
