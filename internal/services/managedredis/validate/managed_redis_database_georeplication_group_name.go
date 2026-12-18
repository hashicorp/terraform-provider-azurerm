// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func ManagedRedisDatabaseGeoreplicationGroupName(val any, argName string) ([]string, []error) {
	return validation.All(
		validation.StringLenBetween(1, 63),
		validation.StringMatch(`^[a-zA-Z0-9-]+$`, "can only contain letters, numbers, and hyphens"),
		validation.StringMatch(`^[a-zA-Z0-9]`, "must start with a letter or number"),
		validation.StringMatch(`[a-zA-Z0-9]$`, "must end with a letter or number"),
		validation.StringDoesNotMatch(`--`, "cannot contain consecutive hyphens"),
	)(val, argName)
}
