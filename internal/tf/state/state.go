// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package state

import "strings"

// IgnoreCase is a StateFunc from helper/schema that converts the
// supplied value to lower before saving to state for consistency.
func IgnoreCase(val any) string { //nolint:deadcode // kept for resources to use
	return strings.ToLower(val.(string))
}
