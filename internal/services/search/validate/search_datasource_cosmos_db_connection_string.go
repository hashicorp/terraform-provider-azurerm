// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"strings"
)

func SearchDatasourceCosmosDBConnectionString(v any, k string) (warnings []string, errors []error) {
	value := v.(string)
	if value == "" {
		errors = append(errors, fmt.Errorf("`%s` must not be empty", k))
		return warnings, errors
	}

	isResourceId := strings.Contains(value, "ResourceId=") && strings.Contains(value, "Database=")
	isAccountKey := strings.Contains(value, "AccountEndpoint=") && strings.Contains(value, "AccountKey=") && strings.Contains(value, "Database=")

	if !isResourceId && !isAccountKey {
		errors = append(errors, fmt.Errorf("`%s` must be in one of the following formats: "+
			"`ResourceId=[resource ID string];Database=[your database id];` or "+
			"`AccountEndpoint=https://[your account name].documents.azure.com;AccountKey=[your account key];Database=[your database id]`", k))
	}

	return warnings, errors
}
