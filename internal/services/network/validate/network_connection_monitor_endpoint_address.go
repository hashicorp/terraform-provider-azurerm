// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"net/url"
)

func NetworkConnectionMonitorEndpointAddress(v any, k string) (warnings []string, errors []error) {
	value := v.(string)

	if len(value) == 0 {
		errors = append(errors, fmt.Errorf("`%s` cannot be an empty string: `%s`", k, value))
		return warnings, errors
	}

	url, err := url.Parse(value)
	if err != nil {
		errors = append(errors, fmt.Errorf("parsing `%s`: `%s`", k, value))
		return warnings, errors
	}

	if url.Scheme != "" || url.RawQuery != "" {
		errors = append(errors, fmt.Errorf("`%s` cannot contain scheme and query parameter: `%s`", k, value))
		return warnings, errors
	}

	return warnings, errors
}
