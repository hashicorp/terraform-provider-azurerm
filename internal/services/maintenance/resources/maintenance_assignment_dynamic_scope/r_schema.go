// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_assignment_dynamic_scope

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/configurationassignments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Dynamic Maintenance Assignment.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"maintenance_configuration_id": {
			Description:      "The ID of the Maintenance Configuration Resource.",
			Type:             pluginsdk.TypeString,
			Required:         true,
			ForceNew:         true,
			ValidateFunc:     maintenanceconfigurations.ValidateMaintenanceConfigurationID,
			DiffSuppressFunc: suppress.CaseDifference,
		},

		"filter": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"locations": {
						Description:  "A list of locations to scope the query to.",
						Type:         pluginsdk.TypeList,
						Optional:     true,
						AtLeastOneOf: []string{"filter.0.locations", "filter.0.os_types", "filter.0.resource_groups", "filter.0.resource_types", "filter.0.tags"},
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"os_types": {
						Description:  "A list of allowed operating systems.",
						Type:         pluginsdk.TypeList,
						Optional:     true,
						AtLeastOneOf: []string{"filter.0.locations", "filter.0.os_types", "filter.0.resource_groups", "filter.0.resource_types", "filter.0.tags"},
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice([]string{
								"Linux",
								"Windows",
							}, true),
						},
					},
					"resource_groups": {
						Description:  "A list of allowed Resource Groups.",
						Type:         pluginsdk.TypeList,
						Optional:     true,
						AtLeastOneOf: []string{"filter.0.locations", "filter.0.os_types", "filter.0.resource_groups", "filter.0.resource_types", "filter.0.tags"},
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
					"resource_types": {
						Description:  "A list of allowed resources.",
						Type:         pluginsdk.TypeList,
						Optional:     true,
						AtLeastOneOf: []string{"filter.0.locations", "filter.0.os_types", "filter.0.resource_groups", "filter.0.resource_types", "filter.0.tags"},
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice([]string{
								"Microsoft.Compute/virtualMachines",
								"Microsoft.HybridCompute/machines",
							}, true),
						},
					},
					"tags": {
						Type:         pluginsdk.TypeList,
						Optional:     true,
						AtLeastOneOf: []string{"filter.0.locations", "filter.0.os_types", "filter.0.resource_groups", "filter.0.resource_types", "filter.0.tags"},
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"tag": {
									Description:  "The tag to filter by.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"values": {
									Description: "A list of values the defined tag can have.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
							},
						},
					},

					"tag_filter": {
						Description:  "Filter VMs by `Any` or `All` specified tags.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      configurationassignments.TagOperatorsAny,
						ValidateFunc: validation.StringInSlice(configurationassignments.PossibleValuesForTagOperators(), true),
						RequiredWith: []string{
							"filter.0.tags",
						},
					},
				},
			},
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
