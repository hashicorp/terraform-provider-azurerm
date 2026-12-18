// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func VaultName(v any, k string) ([]string, []error) {
	return validation.All(
		validation.StringMatch(`^[a-zA-Z0-9-]{3,24}$`, "may only contain alphanumeric characters and dashes and must be between 3-24 chars"),
		validation.StringMatch(`^[a-zA-Z].*[a-zA-Z0-9]$`, "must start with a letter and end with a letter or number"),
		validation.StringDoesNotMatch(`--`, "cannot contain consecutive hyphens (\"--\")"),
	)(v, k)
}
