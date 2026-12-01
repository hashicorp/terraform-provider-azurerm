// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func WorkspaceID(input any, key string) (warnings []string, errors []error) {
	v, ok := input.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected `%s` to be a string", key))
		return
	}

	segments := strings.Split(v, "|")
	if len(segments) == 2 {
		if _, err := validation.IsUUID(segments[0], key); err != nil {
			errors = append(errors, fmt.Errorf("expected the <subscription id> in `%s` to be a valid UUID, but got `%s`", key, segments[0]))
			return
		}
		if _, err := validation.IsUUID(segments[1], key); err != nil {
			errors = append(errors, fmt.Errorf("expected the <workSpace id> in `%s` to be a valid UUID, but got `%s`", key, segments[1]))
			return
		}
	} else {
		errors = append(errors, fmt.Errorf("expected `%s` in the format {<subscription id}|{workSpace id} but got `%s`", key, v))
	}

	return
}
