// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_ipam_pool

import (
	"testing"
)

// TestAddressPrefixesUpdatableInPlace covers the address-space containment rule that CustomizeDiff uses to choose between an
// in-place update and a replacement of the pool. A wrong answer either recreates a pool that has allocations, which Azure
// rejects, or plans an in-place update that Azure rejects. The edge cases (adjacent prefixes, non-canonical CIDRs, mixed
// address families) are impractical to cover with acceptance tests.
func TestAddressPrefixesUpdatableInPlace(t *testing.T) {
	cases := []struct {
		name     string
		old      []string
		new      []string
		expected bool
	}{
		{
			name:     "add disjoint prefix",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"10.0.0.0/24", "10.1.0.0/24"},
			expected: true,
		},
		{
			name:     "remove prefix",
			old:      []string{"10.0.0.0/24", "10.1.0.0/24"},
			new:      []string{"10.0.0.0/24"},
			expected: true,
		},
		{
			name:     "expand prefix",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"10.0.0.0/23"},
			expected: true,
		},
		{
			name:     "shrink to upper half",
			old:      []string{"10.10.0.0/24"},
			new:      []string{"10.10.0.128/25"},
			expected: true,
		},
		{
			name:     "reorder",
			old:      []string{"10.10.0.0/24", "10.11.0.0/24"},
			new:      []string{"10.11.0.0/24", "10.10.0.0/24"},
			expected: true,
		},
		{
			name:     "shrink across adjacent prefixes",
			old:      []string{"10.20.0.0/25", "10.20.0.128/25", "10.20.1.0/24"},
			new:      []string{"10.20.0.0/24"},
			expected: true,
		},
		{
			name:     "split into adjacent prefixes and expand",
			old:      []string{"10.20.0.0/24"},
			new:      []string{"10.20.0.0/25", "10.20.0.128/25", "10.20.1.0/24"},
			expected: true,
		},
		{
			name:     "non-canonical prefix",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"10.0.0.7/23"},
			expected: true,
		},
		{
			name:     "prefix length with leading zero",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"10.0.0.0/023"},
			expected: true,
		},
		{
			name:     "expand IPv6",
			old:      []string{"fd00::/64"},
			new:      []string{"fd00::/63"},
			expected: true,
		},
		{
			name:     "replace with disjoint prefix",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"10.2.0.0/24"},
			expected: false,
		},
		{
			name:     "swap one of two prefixes",
			old:      []string{"10.10.0.0/24", "10.11.0.0/24"},
			new:      []string{"10.10.0.0/24", "10.12.0.0/24"},
			expected: false,
		},
		{
			name:     "shrink one prefix and add another",
			old:      []string{"10.10.0.0/24"},
			new:      []string{"10.10.0.0/25", "10.12.0.0/24"},
			expected: false,
		},
		{
			name:     "partially overlapping prefixes",
			old:      []string{"10.10.0.0/24"},
			new:      []string{"10.10.0.128/25", "10.10.1.0/25"},
			expected: false,
		},
		{
			name:     "replace IPv4 with IPv6",
			old:      []string{"10.0.0.0/24"},
			new:      []string{"fd00::/64"},
			expected: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := addressPrefixesUpdatableInPlace(tc.old, tc.new)
			if err != nil {
				t.Fatalf("unexpected error: %+v", err)
			}
			if actual != tc.expected {
				t.Fatalf("expected %t, got %t", tc.expected, actual)
			}
		})
	}
}
