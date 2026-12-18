// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func VirtualNetworkRuleName(v any, k string) ([]string, []error) {
	return validation.All(
		validation.StringLenBetween(2, 64),
		validation.StringMatch(`^[A-Za-z0-9-\._]*$`, "can only contain alphanumeric characters, underscores, periods and hyphens"),
		validation.StringDoesNotMatch(`-$`, "cannot end with a hyphen"),
		validation.StringDoesNotMatch(`\.$`, "cannot end with a period"),
		validation.StringDoesNotMatch(`^[\._-]`, "cannot start with a period, underscore or hyphen"),
	)(v, k)
}
