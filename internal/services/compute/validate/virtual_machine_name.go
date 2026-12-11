// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func VirtualMachineName(i any, k string) (warnings []string, errors []error) {
	// VM name can be 1-80 characters in length
	return validation.All(
		validation.StringIsNotWhiteSpace,
		validation.StringLenBetween(1, 80),
		validation.StringMatch(`^[a-zA-Z0-9._-]+$`, "may only contain alphanumeric characters, dots, dashes and underscores"),
		validation.StringMatch(`^[a-zA-Z0-9]`, "must begin with an alphanumeric character"),
		validation.StringMatch(`\w$`, "must end with an alphanumeric character or underscore"),
		// Portal: Virtual machine name cannot contain only numbers.
		validation.StringDoesNotMatch(`^\d+$`, "cannot contain only numbers"),
	)(i, k)
}
