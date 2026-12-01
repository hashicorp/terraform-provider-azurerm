// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"time"
)

func Duration(i any, k string) (warnings []string, errors []error) {
	value, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of `%s` to be string", k)}
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		errors = append(errors, fmt.Errorf(
			"`%s` cannot be parsed as a duration: %+v", k, err,
		))
	}
	if duration < 0 {
		errors = append(errors, fmt.Errorf(
			"`%s` must not be negative", k,
		))
	}
	return warnings, errors
}
