// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func FluidRelayServerName(input any, key string) ([]string, []error) {
	return validation.StringMatch(`^[-0-9a-zA-Z]{1,50}$`, "should contain only alphanumeric characters and hyphens, up to 50 characters long")(input, key)
}
