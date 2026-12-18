// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/ctyhelpers"
)

// ExpandOptionalIntWithZero returns a pointer to `rawVal` when the attribute at `path`
// is explicitly configured in the raw Terraform config (including an explicit `0`),
// or `nil` when omitted/null. Falls back to `rawVal != 0` if `d` is nil or raw config
// lookup fails.
func ExpandOptionalIntWithZero(d *ResourceData, path string, rawVal int) *int64 {
	if d != nil {
		if val, diags := d.GetRawConfigAt(ctyhelpers.ConstructCtyPath(path)); !diags.HasError() {
			if val.IsKnown() && !val.IsNull() {
				return new(int64(rawVal))
			}

			return nil
		}
	}

	if rawVal != 0 {
		return pointer.To(int64(rawVal))
	}

	return nil
}
