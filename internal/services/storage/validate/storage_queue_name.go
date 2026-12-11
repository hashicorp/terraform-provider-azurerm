// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func StorageQueueName(v any, k string) ([]string, []error) {
	return validation.All(
		validation.StringMatch(`^[a-z0-9-]+$`, "only lowercase alphanumeric characters and hyphens allowed"),
		validation.StringDoesNotMatch(`^-`, "cannot start with a hyphen"),
		validation.StringDoesNotMatch(`-$`, "cannot end with a hyphen"),
		validation.StringLenBetween(3, 63),
	)(v, k)
}
