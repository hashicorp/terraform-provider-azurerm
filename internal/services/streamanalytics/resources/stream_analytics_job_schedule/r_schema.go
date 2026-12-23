// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stream_analytics_job_schedule

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2021-10-01-preview/streamingjobs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"stream_analytics_job_id": {
			Description:  "The ID of the Stream Analytics Job that should be scheduled or started.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: streamingjobs.ValidateStreamingJobID,
		},

		"start_mode": {
			Description:  "The starting mode of the Stream Analytics Job.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(streamingjobs.PossibleValuesForOutputStartMode(), false),
		},

		"start_time": {
			Description: "The time in ISO8601 format at which the Stream Analytics Job should be started e.g. `2022-04-01T00:00:00Z`. This property can only be specified if `start_mode` is set to `CustomTime`.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// NOTE: O+C There is no sensible default that we can set here, this should remain Computed
			Computed:     true,
			ValidateFunc: validation.ISO8601DateTime,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"last_output_time": {
			Description: "The time at which the Stream Analytics Job last produced an output.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
