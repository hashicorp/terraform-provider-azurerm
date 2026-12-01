// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/parse"
)

func CommunityGalleryImageVersionID(input any, key string) (warnings []string, errors []error) {
	v, ok := input.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected `%s` to be a string", key))
		return
	}

	if _, err := parse.CommunityGalleryImageVersionID(v); err != nil {
		errors = append(errors, err)
	}

	return
}
