// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func HealthbotName(i any, k string) ([]string, []error) {
	return validation.All(
		validation.StringLenBetween(2, 64),
		validation.StringMatch(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`, ""),
	)(i, k)
}
