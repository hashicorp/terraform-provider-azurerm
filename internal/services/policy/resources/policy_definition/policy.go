// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_definition

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2025-01-01/policydefinitions"
	"net/http"
)

func getPolicyDefinitionByID(ctx context.Context, client *policydefinitions.PolicyDefinitionsClient, id resourceids.ResourceId) (*http.Response, *policydefinitions.PolicyDefinition, error) {
	switch id := id.(type) {
	case *policydefinitions.ProviderPolicyDefinitionId:
		resp, err := client.Get(ctx, *id)
		return resp.HttpResponse, resp.Model, err
	case *policydefinitions.Providers2PolicyDefinitionId:
		resp, err := client.GetAtManagementGroup(ctx, *id)
		return resp.HttpResponse, resp.Model, err
	default:
		return nil, nil, fmt.Errorf("`id` was not one of the expected types: %T", id)
	}
}

func expandParameterDefinitionsValueForPolicyDefinition(input string) (*map[string]policydefinitions.ParameterDefinitionsValue, error) {
	var result map[string]policydefinitions.ParameterDefinitionsValue

	err := json.Unmarshal([]byte(input), &result)

	return &result, err
}

func flattenParameterDefinitionsValueToStringForPolicyDefinition(input *map[string]policydefinitions.ParameterDefinitionsValue) (string, error) {
	if input == nil || len(*input) == 0 {
		return "", nil
	}

	result, err := json.Marshal(input)
	if err != nil {
		return "", err
	}

	compactJson := bytes.Buffer{}
	if err := json.Compact(&compactJson, result); err != nil {
		return "", err
	}

	return compactJson.String(), nil
}
