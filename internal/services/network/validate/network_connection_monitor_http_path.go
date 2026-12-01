// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"net/url"
)

func NetworkConnectionMonitorHttpPath(v any, k string) (warnings []string, errors []error) {
	value := v.(string)

	if len(value) == 0 {
		errors = append(errors, fmt.Errorf("`%s` cannot be an empty string: `%s`", k, value))
		return warnings, errors
	}

	path, err := url.ParseRequestURI(value)
	if err != nil {
		errors = append(errors, fmt.Errorf("parsing `%s`: `%s`", k, value))
		return warnings, errors
	}

	if path.IsAbs() {
		errors = append(errors, fmt.Errorf("`%s` only accepts the absolute path: `%s`", k, value))
		return warnings, errors
	}

	return warnings, errors
}
