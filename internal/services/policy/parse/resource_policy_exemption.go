// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"fmt"
	"regexp"
)

type ResourcePolicyExemptionId struct {
	Name       string
	ResourceId string
}

func (id ResourcePolicyExemptionId) ID() string {
	fmtString := "%s/providers/Microsoft.Authorization/policyExemptions/%s"
	return fmt.Sprintf(fmtString, id.ResourceId, id.Name)
}

func NewResourcePolicyExemptionId(resourceID, name string) ResourcePolicyExemptionId {
	return ResourcePolicyExemptionId{
		Name:       name,
		ResourceId: resourceID,
	}
}

// TODO: This paring function is currently suppressing every case difference due to github issue: https://github.com/Azure/azure-rest-api-specs/issues/8353
func ResourcePolicyExemptionID(input string) (*ResourcePolicyExemptionId, error) {
	regex := regexp.MustCompile(`/providers/Microsoft.Authorization/policyExemptions/`)
	if !regex.MatchString(input) {
		return nil, fmt.Errorf("unable to parse Resource Policy Exemption ID `%s`", input)
	}

	segments := regex.Split(input, -1)

	if len(segments) != 2 {
		return nil, fmt.Errorf("unable to parse Resource Policy Exemption ID `%s`: Expected 2 segments after split", input)
	}

	resourceId := segments[0]
	name := segments[1]
	if name == "" {
		return nil, fmt.Errorf("unable to parse Resource Policy Exemption ID `%s`: assignment name is empty", input)
	}

	return &ResourcePolicyExemptionId{
		Name:       name,
		ResourceId: resourceId,
	}, nil
}
