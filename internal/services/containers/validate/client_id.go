// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"errors"
	"fmt"
	"strings"
)

// ClientID validates the ClientID is valid for a Kubernetes Cluster
// lintignore:V013 // the "msi" check returns a specific remediation message, not a generic not-in-slice error
func ClientID(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of `%s` to be string", k)}
	}

	v = strings.TrimSpace(v)
	if v == "" {
		return nil, []error{fmt.Errorf("expected `%s` to not be an empty string, got %v", k, i)}
	}

	// whilst `msi` is valid in ARM, it doesn't make sense in Terraform
	// since we can instead omit the `service_principal` block
	if strings.EqualFold(v, "msi") {
		return nil, []error{
			errors.New("to define an AKS cluster with authentication via MSI - remove the `service_principal` block"),
		}
	}

	return nil, nil
}
