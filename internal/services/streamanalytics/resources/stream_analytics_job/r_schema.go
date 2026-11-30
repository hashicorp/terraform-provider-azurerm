// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stream_analytics_job

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2021-10-01-preview/streamingjobs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func streamAnalyticsJobSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Stream Analytics Job.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"stream_analytics_cluster_id": {
			Description:  "The ID of an existing Stream Analytics Cluster where the Stream Analytics Job should run.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"compatibility_level": {
			Description: "The compatibility level for this job - which controls certain runtime behaviours of the streaming job.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// NOTE: O+C Best Practice from MSFT is to use the latest version 1.2, but API uses 1.0 as the default
			Computed: true,
			ValidateFunc: validation.StringInSlice([]string{
				// values found in the other API the portal uses
				string(streamingjobs.CompatibilityLevelOnePointZero),
				"1.1",
				string(streamingjobs.CompatibilityLevelOnePointTwo),
			}, false),
		},

		"data_locale": {
			Description:  "The Data Locale of the Job, which [should be a supported .NET Culture](https://msdn.microsoft.com/en-us/library/system.globalization.culturetypes(v=vs.110).aspx).",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      "en-US",
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"events_late_arrival_max_delay_in_seconds": {
			Description: "The maximum tolerable delay in seconds where events arriving late could be included.",
			// portal allows for up to 20d 23h 59m 59s
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      5,
			ValidateFunc: validation.IntBetween(-1, 1814399),
		},

		"events_out_of_order_max_delay_in_seconds": {
			Description: "The maximum tolerable delay in seconds where out-of-order events can be adjusted to be back in order.",
			// portal allows for up to 9m 59s
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 599),
		},

		"events_out_of_order_policy": {
			Description:  "The policy which should be applied to events which arrive out of order in the input event stream.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(streamingjobs.EventsOutOfOrderPolicyAdjust),
			ValidateFunc: validation.StringInSlice(streamingjobs.PossibleValuesForEventsOutOfOrderPolicy(), false),
		},

		"type": {
			Description:  "The type of the Stream Analytics Job.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(streamingjobs.JobTypeCloud),
			ValidateFunc: validation.StringInSlice(streamingjobs.PossibleValuesForJobType(), false),
		},

		"output_error_policy": {
			Description:  "The policy which should be applied to events which arrive at the output and cannot be written to the external storage due to being malformed (such as missing column values, column values of wrong type or size).",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(streamingjobs.OutputErrorPolicyDrop),
			ValidateFunc: validation.StringInSlice(streamingjobs.PossibleValuesForOutputErrorPolicy(), false),
		},

		"streaming_units": {
			Description:  "The number of streaming units that the streaming job uses. A conversion table for V2 streaming units can be found [here](https://learn.microsoft.com/azure/stream-analytics/stream-analytics-streaming-unit-consumption#understand-streaming-unit-conversions-and-where-they-apply).",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(1, 120),
		},

		"content_storage_policy": {
			Description:  "The policy for storing stream analytics content.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(streamingjobs.ContentStoragePolicySystemAccount),
			ValidateFunc: validation.StringInSlice(streamingjobs.PossibleValuesForContentStoragePolicy(), false),
		},

		"job_storage_account": {
			Description: "The details of the job Storage Account.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*schema.Schema{
					"authentication_mode": {
						Description: "The authentication mode of the Storage Account.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Default:     string(streamingjobs.AuthenticationModeConnectionString),
						ValidateFunc: validation.StringInSlice([]string{
							string(streamingjobs.AuthenticationModeConnectionString),
							string(streamingjobs.AuthenticationModeMsi),
						}, false),
					},

					"account_name": {
						Description:  "The name of the Azure Storage Account.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"account_key": {
						Description:  "The account key for the Azure Storage Account.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"transformation_query": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"identity": commonschema.SystemOrUserAssignedIdentityOptional(),

		"job_id": {
			Description: "The Job ID assigned by the Stream Analytics Job.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"sku_name": {
			Description: "The SKU Name to use for the Stream Analytics Job.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(streamingjobs.SkuNameStandard),
			ValidateFunc: validation.StringInSlice([]string{
				string(streamingjobs.SkuNameStandard),
				"StandardV2", // missing from swagger as described here https://github.com/Azure/azure-rest-api-specs/issues/27506
			}, false),
		},

		"tags": commonschema.Tags(),
	}
}
