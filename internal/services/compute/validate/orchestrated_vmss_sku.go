// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"strings"
)

const (
	SkuNameMix = "Mix"
)

func OrchestratedVirtualMachineScaleSetSku(input any, key string) (warnings []string, errors []error) {
	v, ok := input.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected `%s` to be a string", key))
		return
	}

	skuParts := strings.Split(v, "_")

	if (input != SkuNameMix && len(skuParts) < 2) || strings.Contains(v, "__") || strings.Contains(v, " ") {
		errors = append(errors, fmt.Errorf("`%s` is not formatted properly, got `%s`", key, v))
	}

	return
}
