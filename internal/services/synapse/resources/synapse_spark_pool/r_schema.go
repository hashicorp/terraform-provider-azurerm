// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package synapse_spark_pool

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/synapse/2021-06-01/bigdatapools"
	"github.com/hashicorp/go-azure-sdk/resource-manager/synapse/2021-06-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/synapse/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func synapseSparkPoolSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Synapse Spark Pool.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SparkPoolName,
		},

		"synapse_workspace_id": {
			Description:  "The ID of the Synapse Workspace where the Synapse Spark Pool should exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.AsGeneratedID(workspaces.ParseWorkspaceIDInsensitively),
		},

		"node_size_family": {
			Description:  "The kind of nodes that the Spark Pool provides.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(bigdatapools.PossibleValuesForNodeSizeFamily(), false),
		},

		"node_size": {
			Description:  "The level of node in the Spark Pool.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(bigdatapools.PossibleValuesForNodeSize(), false),
		},

		"cache_size": {
			Description: "The cache size in the Spark Pool.",
			Type:        pluginsdk.TypeInt,
			Optional:    true,
		},

		"compute_isolation_enabled": {
			Description: "Whether compute isolation is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"dynamic_executor_allocation_enabled": {
			Description: "Whether Dynamic Executor Allocation is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"min_executors": {
			Description:  "The minimum number of executors allocated only when `dynamic_executor_allocation_enabled` set to `true`.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(0, 200),
		},

		"max_executors": {
			Description:  "The maximum number of executors allocated only when `dynamic_executor_allocation_enabled` set to `true`.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(0, 200),
		},

		"node_count": {
			Description: "The number of nodes in the Spark Pool.",
			Type:        pluginsdk.TypeInt,
			Optional:    true,
			// NOTE: O+C There is a bug in the API where this gets set when auto_scale is enabled resulting in a diff
			Computed:     true,
			ValidateFunc: validation.IntBetween(3, 200),
			ExactlyOneOf: []string{"node_count", "auto_scale"},
		},

		"auto_scale": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: []string{"node_count", "auto_scale"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"min_node_count": {
						Description:  "The minimum number of nodes the Spark Pool can support.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(3, 200),
					},

					"max_node_count": {
						Description:  "The maximum number of nodes the Spark Pool can support.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(3, 200),
					},
				},
			},
		},

		"auto_pause": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"delay_in_minutes": {
						Description:  "Number of minutes of idle time before the Spark Pool is automatically paused.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(5, 10080),
					},
				},
			},
		},

		"session_level_packages_enabled": {
			Description: "Whether session level packages are enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"spark_config": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"content": {
						Description:  "The contents of a spark configuration.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"filename": {
						Description:  "The name of the file where the spark configuration `content` will be stored.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"spark_events_folder": {
			Description: "The Spark events folder.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "/events",
		},

		"spark_log_folder": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			Default:  "/logs",
		},

		"library_requirement": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"content": {
						Description: "The content of library requirements.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"filename": {
						Description: "The name of the library requirements file.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"spark_version": {
			Description: "The Apache Spark version.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"3.4",
				"3.5",
			}, false),
		},

		"tags": commonschema.Tags(),
	}
}
