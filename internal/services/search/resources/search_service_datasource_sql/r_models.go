// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package search_service_datasource_sql

import "github.com/hashicorp/terraform-provider-azurerm/internal/services/search/schema"

type SearchServiceDatasourceSqlModel struct {
	Name                               string                                      `tfschema:"name"`
	SearchServiceEndpoint              string                                      `tfschema:"search_service_endpoint"`
	TableOrViewName                    string                                      `tfschema:"table_or_view_name"`
	ConnectionStringWOVersion          int64                                       `tfschema:"connection_string_wo_version"`
	Description                        string                                      `tfschema:"description"`
	HighWaterMarkColumnName            string                                      `tfschema:"high_water_mark_column_name"`
	SqlIntegratedChangeTrackingEnabled bool                                        `tfschema:"sql_integrated_change_tracking_enabled"`
	SoftDeleteColumnName               string                                      `tfschema:"soft_delete_column_name"`
	SoftDeleteMarkerValue              string                                      `tfschema:"soft_delete_marker_value"`
	EncryptionKey                      []schema.SearchDatasourceEncryptionKeyModel `tfschema:"encryption_key"`
}

func (r Resource) ModelObject() any {
	return &SearchServiceDatasourceSqlModel{}
}
