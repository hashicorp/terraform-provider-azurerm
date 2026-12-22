// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package log_analytics_cluster

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/loganalytics/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (l Resource) Arguments() map[string]*pluginsdk.Schema {
	s := map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Log Analytics Cluster.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.LogAnalyticsClusterName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"identity": commonschema.SystemOrUserAssignedIdentityRequiredForceNew(),

		"double_encryption_enabled": {
			Description: "Whether double encryption is enabled for the Log Analytics Cluster.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"size_gb": {
			Description:  "The capacity of the Log Analytics Cluster is specified in GB/day.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      100,
			ValidateFunc: validation.IntInSlice([]int{100, 200, 300, 400, 500, 1000, 2000, 5000, 10000, 25000, 50000}),
		},

		"tags": commonschema.Tags(),
	}

	if !features.SixPointOh() {
		s["double_encryption_enabled"] = &pluginsdk.Schema{
			Description: "Whether double encryption is enabled for the Log Analytics Cluster.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			// NOTE: O+C Azure determines the default value based on region.
			Computed: true,
			ForceNew: true,
		}
	}

	return s
}

func (l Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"cluster_id": {
			Description: "The GUID of the cluster.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
