// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func ConfidentialLedgerName(v any, k string) (warnings []string, errors []error) {
	return validation.All(
		validation.StringLenBetween(1, 32),
		validation.StringDoesNotMatch(`^-`, "may not start with a dash"),
		validation.StringDoesNotMatch(`-$`, "may not end with a dash"),
		// regex pulled from https://learn.microsoft.com/rest/api/resources/resourcegroups/createorupdate
		validation.StringMatch(`^[^\-][A-Za-z0-9\-]{1,33}[^\-]$`, "may only contain alphanumeric characters and dash"),
	)(v, k)
}
