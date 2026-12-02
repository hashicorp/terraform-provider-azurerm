// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_definition

import (
	"context"
	"fmt"
	"time"

	"encoding/json"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2025-01-01/policydefinitions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"reflect"
	"strings"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a policy rule definition on a Management Group or your provider subscription.",
		Create:      resourcePolicyDefinitionCreateUpdate,
		Update:      resourcePolicyDefinitionCreateUpdate,
		Read:        resourcePolicyDefinitionRead,
		Delete:      resourcePolicyDefinitionDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.PolicyDefinitionID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: resourcePolicyDefinitionSchema(),

		CustomizeDiff: pluginsdk.CustomizeDiffShim(func(ctx context.Context, d *pluginsdk.ResourceDiff, v any) error {
			// `parameters` cannot have values removed so we'll ForceNew if there are less parameters between Terraform runs
			if d.HasChange("parameters") {
				oldParametersRaw, newParametersRaw := d.GetChange("parameters")
				if oldParametersString := oldParametersRaw.(string); oldParametersString != "" {
					newParametersString := newParametersRaw.(string)
					if newParametersString == "" {
						return d.ForceNew("parameters")
					}

					oldParameters, err := expandParameterDefinitionsValueForPolicyDefinition(oldParametersString)
					if err != nil {
						return fmt.Errorf("expanding JSON for `parameters`: %+v", err)
					}

					newParameters, err := expandParameterDefinitionsValueForPolicyDefinition(newParametersString)
					if err != nil {
						return fmt.Errorf("expanding JSON for `parameters`: %+v", err)
					}

					if len(*newParameters) < len(*oldParameters) {
						return d.ForceNew("parameters")
					}
				}
			}

			return nil
		}),
	}
}

// The SDK normalizes parameter type casing, so ignore those differences without ignoring case-sensitive values elsewhere in the JSON for existing resources.
func policyDefinitionParametersDiffSuppressFunc(_, old, new string, _ *pluginsdk.ResourceData) bool {
	var oldParameters, newParameters map[string]any
	if err := json.Unmarshal([]byte(old), &oldParameters); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(new), &newParameters); err != nil {
		return false
	}

	for _, parameters := range []map[string]any{oldParameters, newParameters} {
		for _, parameter := range parameters {
			definition, ok := parameter.(map[string]any)
			if !ok {
				continue
			}
			parameterType, ok := definition["type"].(string)
			if !ok {
				continue
			}
			for _, knownType := range policydefinitions.PossibleValuesForParameterType() {
				if strings.EqualFold(parameterType, knownType) {
					definition["type"] = knownType
					break
				}
			}
		}
	}

	return reflect.DeepEqual(oldParameters, newParameters)
}
