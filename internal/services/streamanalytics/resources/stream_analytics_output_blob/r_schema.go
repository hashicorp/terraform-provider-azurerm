// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stream_analytics_output_blob

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2021-10-01-preview/outputs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/streamanalytics/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/streamanalytics/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func streamAnalyticsOutputBlobSchema() map[string]*pluginsdk.Schema {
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

		"resource_group_name": commonschema.ResourceGroupName(),

		"date_format": {
			Description:  "The date format. Wherever `{date}` appears in `path_pattern`, the value of this property is used as the date format instead.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"path_pattern": {
			Description: "The blob path pattern. Not a regular expression. It represents a pattern against which blob names will be matched to determine whether they should be included as input or output to the job.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"storage_account_name": {
			Description:  "The name of the Storage Account.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"storage_container_name": {
			Description:  "The name of the Container within the Storage Account.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"time_format": {
			Description:  "The time format. Wherever `{time}` appears in `path_pattern`, the value of this property is used as the time format instead.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"serialization": helpers.SchemaStreamAnalyticsOutputSerialization(),

		"authentication_mode": {
			Description: "The authentication mode for the Stream Output.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(outputs.AuthenticationModeConnectionString),
			ValidateFunc: validation.StringInSlice([]string{
				string(outputs.AuthenticationModeConnectionString),
				string(outputs.AuthenticationModeMsi),
			}, false),
		},

		"batch_max_wait_time": {
			Description:  "The maximum wait time per batch in `hh:mm:ss` e.g. `00:02:00` for two minutes.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validate.BatchMaxWaitTime,
		},
		"batch_min_rows": {
			Description:  "The minimum number of rows per batch (must be between `0` and `1000000`).",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(0, 1000000),
		},

		"storage_account_key": {
			Description:  "The Access Key which should be used to connect to this Storage Account.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"blob_write_mode": {
			Description:  "Whether blob blocks are either committed automatically or appended.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(outputs.BlobWriteModeAppend),
			ValidateFunc: validation.StringInSlice(outputs.PossibleValuesForBlobWriteMode(), false),
		},
	}
}
