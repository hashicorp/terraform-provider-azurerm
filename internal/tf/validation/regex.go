// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"fmt"
	"regexp"
)

func RegExHelper(i any, k, r string) (match bool, errors []error) {
	v, ok := i.(string)
	if !ok {
		return false, []error{fmt.Errorf("expected type of `%s` to be string", k)}
	}

	if regexp.MustCompile(r).MatchString(v) {
		return true, nil
	}

	return false, []error{fmt.Errorf("`%s` did not match regex `%s`", k, r)}
}
