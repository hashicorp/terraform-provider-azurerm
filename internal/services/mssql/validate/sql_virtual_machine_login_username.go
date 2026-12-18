// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SqlVirtualMachineLoginUserName(i any, k string) ([]string, []error) {
	return validation.StringMatch(`^[^\\/"\[\]:|<>+=;,?* .]{2,128}$`, "cannot contain special characters '\\/\"[]:|<>+=;,?* .'")(i, k)
}
