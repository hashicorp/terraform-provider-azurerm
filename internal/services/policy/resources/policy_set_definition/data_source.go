// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_set_definition

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Azure/azure-sdk-for-go/services/preview/resources/mgmt/2021-06-01-preview/policy" //nolint:staticcheck
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Policy Set Definition.",
		Read:        dataSourcePolicySetDefinitionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"display_name": {
					Description:  "The display name of the Policy Set Definition.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{"name", "display_name"},
				},

				"name": {
					Description:  "The name of the Policy Set Definition.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{"name", "display_name"},
				},

				"management_group_name": {
					Description: "Only retrieve Policy Set Definitions from this Management Group.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"description": {
					Description: "The Description of the Policy Set Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"metadata": {
					Description: "Any Metadata defined in the Policy Set Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"parameters": {
					Description: "Any Parameters defined in the Policy Set Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"policy_definitions": {
					Description: "The policy definitions contained within the Policy Set Definition.",
					// TODO -- remove in the next major version
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"policy_definition_reference": { // TODO -- rename this back to `policy_definition` after the deprecation
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"policy_definition_id": {
								Description: "The ID of the policy definition or Policy Set Definition that is included in this Policy Set Definition.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"parameters": {
								Description: "The mapping of the parameter values for the referenced policy rule. The keys are the parameter names.",
								// TODO -- remove this attribute in the next major version
								Type:     pluginsdk.TypeMap,
								Computed: true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"parameter_values": {
								Description: "The parameter values for the referenced policy rule. This field is a JSON object.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"reference_id": {
								Description: "The unique ID within this Policy Set Definition for this policy definition reference.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"policy_group_names": {
								Description: "The list of names of the policy definition groups that this policy definition reference belongs to.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"policy_type": {
					Description: "The Type of the Policy Set Definition.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"policy_definition_group": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of this policy definition group.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"display_name": {
								Description: "The display name of this policy definition group.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"category": {
								Description: "The category of this policy definition group.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"description": {
								Description: "The description of this policy definition group.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"additional_metadata_resource_id": {
								Description: "The ID of a resource that contains additional metadata about this policy definition group.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourcePolicySetDefinitionRead(d *pluginsdk.ResourceData, meta any) error {
	client := policyclient.From(meta).SetDefinitionsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	displayName := d.Get("display_name").(string)
	managementGroupID := d.Get("management_group_name").(string)

	var setDefinition policy.SetDefinition
	var err error

	// we marked `display_name` and `name` as `ExactlyOneOf`, therefore there will only be one of display_name and name that have non-empty value here
	if displayName != "" {
		setDefinition, err = getPolicySetDefinitionByDisplayName(ctx, client, displayName, managementGroupID)
		if err != nil {
			return fmt.Errorf("reading Policy Set Definition (Display Name %q): %+v", displayName, err)
		}
	}
	if name != "" {
		setDefinition, err = getPolicySetDefinitionByName(ctx, client, name, managementGroupID)
		if err != nil {
			return fmt.Errorf("reading Policy Set Definition %q: %+v", name, err)
		}
	}

	if setDefinition.ID == nil || *setDefinition.ID == "" {
		return fmt.Errorf("empty or nil ID returned for Policy Set Definition %q", name)
	}

	id, err := parse.PolicySetDefinitionID(*setDefinition.ID)
	if err != nil {
		return fmt.Errorf("parsing Policy Set Definition %q: %+v", *setDefinition.ID, err)
	}

	d.SetId(id.Id)
	d.Set("name", setDefinition.Name)
	d.Set("display_name", setDefinition.DisplayName)
	d.Set("description", setDefinition.Description)
	d.Set("policy_type", setDefinition.PolicyType)
	d.Set("metadata", helpers.FlattenJSON(setDefinition.Metadata))

	if paramsStr, err := helpers.FlattenParameterDefinitionsValueToStringTrack1(setDefinition.Parameters); err != nil {
		return fmt.Errorf("flattening JSON for `parameters`: %+v", err)
	} else {
		d.Set("parameters", paramsStr)
	}

	definitionBytes, err := json.Marshal(setDefinition.PolicyDefinitions)
	if err != nil {
		return fmt.Errorf("flattening JSON for `policy_definitions`: %+v", err)
	}
	d.Set("policy_definitions", string(definitionBytes))

	references, err := flattenAzureRMPolicySetDefinitionPolicyDefinitionsTrack1(setDefinition.PolicyDefinitions)
	if err != nil {
		return fmt.Errorf("flattening `policy_definition_reference`: %+v", err)
	}
	if err := d.Set("policy_definition_reference", references); err != nil {
		return fmt.Errorf("setting `policy_definition_reference`: %+v", err)
	}

	if err := d.Set("policy_definition_group", flattenAzureRMPolicySetDefinitionPolicyGroupsTrack1(setDefinition.PolicyDefinitionGroups)); err != nil {
		return fmt.Errorf("setting `policy_definition_group`: %+v", err)
	}

	return nil
}

func flattenAzureRMPolicySetDefinitionPolicyDefinitionsTrack1(input *[]policy.DefinitionReference) ([]any, error) {
	result := make([]any, 0)
	if input == nil {
		return result, nil
	}

	for _, definition := range *input {
		policyDefinitionID := pointer.From(definition.PolicyDefinitionID)

		parametersMap := make(map[string]any)
		for k, v := range definition.Parameters {
			if v == nil {
				continue
			}
			parametersMap[k] = fmt.Sprintf("%v", v.Value) // map in terraform only accepts string as its values, therefore we have to convert the value to string
		}

		parameterValues, err := flattenParameterValuesValueToStringTrack1(definition.Parameters)
		if err != nil {
			return nil, fmt.Errorf("serializing JSON from `parameter_values`: %+v", err)
		}

		policyDefinitionReference := pointer.From(definition.PolicyDefinitionReferenceID)

		result = append(result, map[string]any{
			"policy_definition_id": policyDefinitionID,
			"parameter_values":     parameterValues,
			"reference_id":         policyDefinitionReference,
			"policy_group_names":   pluginsdk.FlattenSlice(definition.GroupNames),
		})
	}
	return result, nil
}

func flattenAzureRMPolicySetDefinitionPolicyGroupsTrack1(input *[]policy.DefinitionGroup) []any {
	result := make([]any, 0)
	if input == nil {
		return result
	}

	for _, group := range *input {
		name := pointer.From(group.Name)
		displayName := pointer.From(group.DisplayName)
		category := pointer.From(group.Category)
		description := pointer.From(group.Description)
		metadataID := pointer.From(group.AdditionalMetadataID)

		result = append(result, map[string]any{
			"name":                            name,
			"display_name":                    displayName,
			"category":                        category,
			"description":                     description,
			"additional_metadata_resource_id": metadataID,
		})
	}

	return result
}
