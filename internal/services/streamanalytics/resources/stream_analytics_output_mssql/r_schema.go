// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stream_analytics_output_mssql

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2021-10-01-preview/outputs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func streamAnalyticsOutputMssqlSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Stream Output.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"stream_analytics_job_name": {
			Description:  "The name of the Stream Analytics Job.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": {
			Description:  "The name of the Resource Group where the Stream Analytics Job exists.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"server": {
			Description:  "The SQL server URL.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"database": {
			Description:  "The MS SQL database name where the reference table exists.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"table": {
			Description:  "Table in the database that the output points to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"user": {
			Description:  "Username used to login to the Microsoft SQL Server.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"password": {
			Description:  "Password used together with username, to login to the Microsoft SQL Server.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"max_batch_count": {
			Description:  "The max batch count to write to the SQL Database.",
			Type:         pluginsdk.TypeFloat,
			Optional:     true,
			Default:      10000,
			ValidateFunc: validation.FloatBetween(1, 1073741824),
		},

		"max_writer_count": {
			Description:  "The max writer count for the SQL Database.",
			Type:         pluginsdk.TypeFloat,
			Optional:     true,
			Default:      1,
			ValidateFunc: validation.FloatBetween(0, 1),
		},

		"authentication_mode": {
			Description: "The authentication mode for the Stream Output.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(outputs.AuthenticationModeConnectionString),
			ValidateFunc: validation.StringInSlice([]string{
				string(outputs.AuthenticationModeMsi),
				string(outputs.AuthenticationModeConnectionString),
			}, false),
		},
	}
}
