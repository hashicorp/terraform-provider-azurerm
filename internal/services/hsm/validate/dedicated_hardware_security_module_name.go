// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func DedicatedHardwareSecurityModuleName(i any, k string) ([]string, []error) {
	return validation.All(
		validation.StringMatch(`^[a-zA-Z][a-zA-Z0-9-]{1,22}[a-zA-Z0-9]$`, "must be between 3 and 24 alphanumeric characters. It must begin with a letter, end with a letter or digit"),
		// No consecutive hyphens
		validation.StringDoesNotMatch("(--)", "must not contain any consecutive hyphens"),
	)(i, k)
}
