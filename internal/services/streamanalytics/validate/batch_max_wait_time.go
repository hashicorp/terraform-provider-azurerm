// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func BatchMaxWaitTime(input any, key string) ([]string, []error) {
	return validation.StringMatch(`[0-9]{2}:[0-9]{2}:[0-9]{2}`, "must have the following format hh:mm:ss")(input, key)
}
