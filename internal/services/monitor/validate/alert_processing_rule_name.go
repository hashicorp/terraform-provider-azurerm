// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"regexp"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func AlertProcessingRuleName(i any, k string) ([]string, []error) {
	return validation.StringMatch(regexp.MustCompile(`^[a-zA-Z\d]([a-zA-Z\d _-]*[a-zA-Z\d_-])?$`), "should begin with a letter or number, contain only letters, numbers, spaces, underscores and hyphens, and not end with a space")(i, k)
}
