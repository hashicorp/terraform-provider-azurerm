// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func CustomProviderName(v any, k string) ([]string, []error) {
	return validation.All(
		validation.StringDoesNotMatch(`^[\s]+$`, "must not consist of whitespace"),
		validation.StringMatch(`^[a-zA-Z0-9_]+$`, "may only contain letters and digits"),
		validation.StringLenBetween(3, 63),
	)(v, k)
}
