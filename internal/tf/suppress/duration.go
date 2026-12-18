// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package suppress

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickb777/period"
)

// ISO8601Duration suppresses the diff when both values are ISO 8601 durations of the same length,
// for example `PT3M` and `P0DT0H3M0S`. Azure often returns a shortened form of the value it was sent.
// Days are treated as 24 hours, which matches how Azure stores these values (as a TimeSpan).
func ISO8601Duration(_, old, new string, _ *schema.ResourceData) bool {
	if old == new {
		return true
	}

	o, err := period.Parse(old)
	if err != nil {
		return false
	}
	n, err := period.Parse(new)
	if err != nil {
		return false
	}

	diff, err := o.Subtract(n)
	if err != nil {
		return false
	}

	return diff.Normalise(false).IsZero()
}
