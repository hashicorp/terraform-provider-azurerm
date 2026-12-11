// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import "github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectconnectionresource"

func expandConnectionID(input string) (*[]string, error) {
	if input == "" {
		return nil, nil
	}

	connectionID, err := projectconnectionresource.ParseProjectConnectionID(input)
	if err != nil {
		return nil, err
	}

	return &[]string{connectionID.ConnectionName}, nil
}
