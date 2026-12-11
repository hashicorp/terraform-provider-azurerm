// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func PrivateConnectionResourceAlias(input any, key string) ([]string, []error) {
	return validation.StringMatch(
		`\.azure\.privatelinkservice$`,
		"expected to have suffix `.azure.privatelinkservice`",
	)(input, key)
}
