// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func UpgradeTimeout(v any, k string) (warnings []string, errors []error) {
	return validation.StringMatch(
		`^(\d+\.)?([0-1][0-9]|[2][0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9][0-9])?$`,
		"The timeout duration must be in this format [d.]hh:mm:ss[.ms].",
	)(v, k)
}
