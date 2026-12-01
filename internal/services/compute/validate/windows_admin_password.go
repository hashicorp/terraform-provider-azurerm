// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"regexp"
	"strings"
)

// WindowsAdminPassword validates that admin_password meets the Azure API requirements for Windows Virtual Machines.
// lintignore:V012,V013,V011 // false positive - this validates a password; the int comparisons check length and complexity rule counts, the string comparisons check the disallowed-passwords list
func WindowsAdminPassword(i any, k string) (warnings []string, errors []error) {
	// adminPassword must be a string.
	v, ok := i.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected `%s` to be a string but it was not", k))
		return warnings, errors
	}

	// adminPassword must not be empty.
	if strings.TrimSpace(v) == "" {
		errors = append(errors, fmt.Errorf("`%s` must not be empty", k))
		return warnings, errors
	}

	// adminPassword Min-length is 8 characters and Max-length is 123 characters.
	if len(v) < 8 || len(v) > 123 {
		errors = append(errors, fmt.Errorf("`%s` most be between %d and %d characters, got %d", k, 8, 123, len(v)))
	}

	// adminPassword cannot match the following disallowed names.
	disallowedNames := []string{"abc@123", "P@$$w0rd", "P@ssw0rd", "P@ssword123", "Pa$$word", "pass@word1", "Password!", "Password1", "Password22", "iloveyou!"}
	for _, value := range disallowedNames {
		if value == v {
			errors = append(errors, fmt.Errorf("`%s` specified is not allowed, got `%s`, cannot match: `%s`", k, v, strings.Join(disallowedNames, ", ")))
		}
	}

	// adminPassword has to fulfil 3 out of these 4 conditions: Has lower characters, Has upper characters, Has a digit, Has a special character (Regex match [\W_])
	conditions := 0
	tests := []string{"[a-z]", "[A-Z]", "[0-9]", "[^\\d\\w]"}
	for _, test := range tests {
		t, _ := regexp.MatchString(test, v)
		if t {
			conditions++
		}
	}
	if conditions < 3 {
		errors = append(errors, fmt.Errorf("`%s` has to fulfil 3 out of these 4 conditions: Has lower characters, Has upper characters, Has a digit, Has a special character other than `_`, fulfilled only %d conditions", k, conditions))
	}

	return warnings, errors
}
