// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chaos_studio_experiment

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
		"name": {
			Description: "The name which should be used for this Chaos Studio Experiment.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"resource_group_name": commonschema.ResourceGroupName(),
		"selectors": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of this Selector.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"chaos_studio_target_ids": {
						Description: "A list of Chaos Studio Target IDs that should be part of this Selector.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: commonids.ValidateChaosStudioTargetID,
						},
					},
				},
			},
		},
		"steps": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the Step.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"branch": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MinItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "The name of the branch.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"actions": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MinItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"action_type": {
												Description: "The type of action that should be added to the experiment.",
												Type:        pluginsdk.TypeString,
												Required:    true,
												ValidateFunc: validation.StringInSlice([]string{
													continuousActionType,
													delayActionType,
													discreteActionType,
												}, false),
											},
											// the different types of actions require different properties to be set
											// which is why the validation for these is done in expandActions
											"urn": {
												Description: "The Unique Resource Name of the action, this value is provided by the `azurerm_chaos_studio_capability` resource e.g. `azurerm_chaos_studio_capability.example.urn`. This must be specified if the `action_type` is `continuous` or `discrete`.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},
											"selector_name": {
												Description: "The name of the Selector to which this action should apply to. This must be specified if the `action_type` is `continuous` or `discrete`.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},
											"duration": {
												Description: "An ISO8601 formatted string specifying the duration for a `delay` or `continuous` action.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},
											"parameters": {
												Description: "A key-value map of additional parameters to configure the action. The values that are accepted by this depend on the `urn` i.e. the capability/fault that is applied.",
												Type:        pluginsdk.TypeMap,
												Optional:    true,
												Elem: &pluginsdk.Schema{
													Type: pluginsdk.TypeString,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"identity": commonschema.SystemOrUserAssignedIdentityOptional(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
