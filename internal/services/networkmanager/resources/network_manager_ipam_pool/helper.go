// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_ipam_pool

import (
	"fmt"
	"net"
	"net/netip"
)

// addressPrefixesUpdatableInPlace reports whether Azure accepts changing a pool's address prefixes from `oldPrefixes`
// to `newPrefixes` without recreating the pool, which is only the case when one address space contains the other.
func addressPrefixesUpdatableInPlace(oldPrefixes, newPrefixes []string) (bool, error) {
	oldSpace, err := parsePrefixes(oldPrefixes)
	if err != nil {
		return false, err
	}

	newSpace, err := parsePrefixes(newPrefixes)
	if err != nil {
		return false, err
	}

	return covers(oldSpace, newSpace) || covers(newSpace, oldSpace), nil
}

// parsePrefixes uses `net.ParseCIDR`, as `validation.IsCIDR` does, so every value the schema accepts can be parsed.
func parsePrefixes(values []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, v := range values {
		_, network, err := net.ParseCIDR(v)
		if err != nil {
			return nil, fmt.Errorf("parsing `%s`: %+v", v, err)
		}

		addr, _ := netip.AddrFromSlice(network.IP)
		bits, _ := network.Mask.Size()
		prefixes = append(prefixes, netip.PrefixFrom(addr, bits))
	}

	return prefixes, nil
}

// covers reports whether every address in `prefixes` is inside `space`.
func covers(space, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if !coversPrefix(space, p) {
			return false
		}
	}

	return true
}

// coversPrefix reports whether every address in `p` is inside `space`. Either one prefix in `space` contains `p`,
// or smaller prefixes in `space` together cover it, in which case both halves of `p` must be covered.
func coversPrefix(space []netip.Prefix, p netip.Prefix) bool {
	overlaps := false
	for _, s := range space {
		if s.Bits() <= p.Bits() && s.Contains(p.Addr()) {
			return true
		}

		overlaps = overlaps || s.Overlaps(p)
	}

	if !overlaps {
		return false
	}

	lower, upper := halves(p)

	return coversPrefix(space, lower) && coversPrefix(space, upper)
}

// halves splits `p` into its lower and upper half, e.g. `10.0.0.0/24` into `10.0.0.0/25` and `10.0.0.128/25`.
func halves(p netip.Prefix) (netip.Prefix, netip.Prefix) {
	upper := p.Addr().AsSlice()
	upper[p.Bits()/8] |= 0x80 >> (p.Bits() % 8)
	upperAddr, _ := netip.AddrFromSlice(upper)

	return netip.PrefixFrom(p.Addr(), p.Bits()+1), netip.PrefixFrom(upperAddr, p.Bits()+1)
}
