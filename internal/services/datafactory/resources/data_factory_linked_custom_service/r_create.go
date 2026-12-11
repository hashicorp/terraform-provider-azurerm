// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_custom_service

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
)

func expandDataFactoryLinkedServiceIntegrationRuntimeV2(input []any) *linkedservices.IntegrationRuntimeReference {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)
	return &linkedservices.IntegrationRuntimeReference{
		ReferenceName: v["name"].(string),
		Type:          linkedservices.IntegrationRuntimeReferenceTypeIntegrationRuntimeReference,
		Parameters:    pointer.To(v["parameters"].(map[string]any)),
	}
}

func expandLinkedServiceParameters(input map[string]any) map[string]linkedservices.ParameterSpecification {
	output := make(map[string]linkedservices.ParameterSpecification)

	for k, v := range input {
		output[k] = linkedservices.ParameterSpecification{
			Type:         linkedservices.ParameterTypeString,
			DefaultValue: pointer.To(any(v.(string))),
		}
	}

	return output
}
