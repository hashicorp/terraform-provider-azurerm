// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func CertificateIssuerName(v any, k string) ([]string, []error) {
	return validation.StringMatch(`^[0-9a-zA-Z-]+$`, "may only contain alphanumeric characters and dashes")(v, k)
}
