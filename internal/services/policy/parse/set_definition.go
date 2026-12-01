// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"fmt"
	"regexp"
)

type PolicySetDefinitionId struct {
	Name string
	Id   string
	PolicyScopeId
}

// TODO: This parsing function is currently suppressing case difference due to github issue: https://github.com/Azure/azure-rest-api-specs/issues/8353
func PolicySetDefinitionID(input string) (*PolicySetDefinitionId, error) {
	// in general, the id of a set definition should be (for custom policy set definition):
	// {scope}/providers/Microsoft.Authorization/policySetDefinitions/{name}
	// and for built-in policy-set-definition
	// /providers/Microsoft.Authorization/policySetDefinitions/{name}
	regex := regexp.MustCompile(`/providers/[Mm]icrosoft\.[Aa]uthorization/policy[Ss]et[Dd]efinitions/`)
	if !regex.MatchString(input) {
		return nil, fmt.Errorf("unable to parse Policy Set Definition ID `%s`", input)
	}

	segments := regex.Split(input, -1)

	if len(segments) != 2 {
		return nil, fmt.Errorf("unable to parse Policy Set Definition ID `%s`: Expected 2 segments after split", input)
	}

	scope := segments[0]
	name := segments[1]
	if name == "" {
		return nil, fmt.Errorf("unable to parse Policy Set Definition ID `%s`: set definition name is empty", input)
	}

	if scope == "" {
		return &PolicySetDefinitionId{
			Name: name,
			Id:   input,
		}, nil
	}

	scopeId, err := PolicyScopeID(scope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse Policy Set Definition ID `%s`: %+v", input, err)
	}

	return &PolicySetDefinitionId{
		Name:          name,
		Id:            input,
		PolicyScopeId: scopeId,
	}, nil
}
