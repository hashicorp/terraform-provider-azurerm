// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func ValidateStorageDataLakeGen2FileSystemName(v any, k string) ([]string, []error) {
	return validation.All(
		validation.StringMatch(`^\$root$|^[0-9a-z-]+$`, "only lowercase alphanumeric characters and hyphens allowed"),
		validation.StringLenBetween(3, 63),
		validation.StringDoesNotMatch(`^-`, "cannot begin with a hyphen"),
	)(v, k)
}
