// Package netsrc canonicalizes the addresses a user's token may connect from.
//
// The rules live here, and not in SQL, because they are properties of IP addresses: masking
// a prefix to its network, folding an IPv4-mapped IPv6 address to IPv4, and deciding that two
// spellings are the same range. The database stores only the resulting text. Checking a
// connection uses the same rules, so a mapped source matches the prefix stored for the IPv4
// address it carries.
package netsrc

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
)

// MaxSources is the most prefixes one user may allow. The limit is on the canonical set,
// after duplicates are dropped, so repeating one address does not count more than once.
const MaxSources = 64

// mappedBits is the length of the IPv4-mapped IPv6 range (::ffff:0:0/96). A prefix at least
// this long that still names a mapped address is exactly one IPv4 prefix. A shorter IPv6
// prefix that contains mappedAddr overlaps that range only in part and is rejected.
const mappedBits = 96

// mappedAddr is the network address of the IPv4-mapped IPv6 range.
var mappedAddr = netip.MustParseAddr("::ffff:0:0")

// ErrTooManySources is returned by Normalize when the canonical set would have more than
// MaxSources prefixes. The input is rejected as a whole; it is not truncated.
var ErrTooManySources = errors.New("at most 64 addresses or networks")

// Normalize returns the canonical prefixes for values, in lexicographic order of their text.
// The schema keeps a set and has no position column. This order is the same as ORDER BY
// prefix, so a value just written and a value read back are the same list.
//
// An address is stored as the prefix of all its bits (/32 or /128). A prefix is reduced to
// its network address. Text is lowercase, as netip prints it. An IPv4-mapped IPv6 address,
// and a prefix that lies entirely inside the IPv4-mapped range, is stored as IPv4, so it is
// the same entry as the IPv4 range it names. An IPv6 prefix shorter than that range whose
// addresses include mapped addresses is rejected: it is neither one IPv4 range nor an IPv6
// range that excludes them, and a mapped source is compared as IPv4. Duplicates of a
// canonical prefix are dropped.
//
// A value that is not an address or a CIDR fails the whole call. A zone (fe80::1%eth0) is
// rejected: a zone index is local to one host and is not a source the server can match later.
func Normalize(values []string) ([]netip.Prefix, error) {
	seen := make(map[netip.Prefix]struct{}, len(values))
	out := make([]netip.Prefix, 0, len(values))
	for _, v := range values {
		p, err := parse(v)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if len(out) > MaxSources {
		return nil, ErrTooManySources
	}
	slices.SortFunc(out, func(a, b netip.Prefix) int {
		return strings.Compare(a.String(), b.String())
	})
	return out, nil
}

// parse accepts one IPv4 or IPv6 address, or one CIDR, and returns its canonical prefix.
func parse(s string) (netip.Prefix, error) {
	invalid := fmt.Errorf("invalid address or network %q", s)
	if addr, err := netip.ParseAddr(s); err == nil {
		if addr.Zone() != "" {
			return netip.Prefix{}, invalid
		}
		// Unmap before taking the bit length: a mapped address is 128 bits of IPv6, and the
		// address it carries is 32 bits of IPv4.
		addr = addr.Unmap()
		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}
	p, err := netip.ParsePrefix(s)
	if err != nil || p.Addr().Zone() != "" {
		return netip.Prefix{}, invalid
	}
	p = p.Masked()
	// Shorter than ::ffff:0:0/96, and still containing that range's network address: the
	// prefix covers some mapped addresses and some that are not. Mapped sources are compared
	// as IPv4, so this prefix would not mean one IPv4 range. The error quotes the text the
	// caller passed, before masking.
	if !p.Addr().Is4() && p.Bits() < mappedBits && p.Contains(mappedAddr) {
		return netip.Prefix{}, invalid
	}
	return canonical(p), nil
}

// canonical reduces p to the form that is stored: the network address, and IPv4 when the
// whole prefix is inside the IPv4-mapped range.
func canonical(p netip.Prefix) netip.Prefix {
	p = p.Masked()
	addr := p.Addr()
	if addr.Is4In6() && p.Bits() >= mappedBits {
		p = netip.PrefixFrom(addr.Unmap(), p.Bits()-mappedBits).Masked()
	}
	return p
}

// Allowed reports whether addr is inside one of the prefixes. An empty set allows every
// address, including an invalid one: a user with no rows is unrestricted, and the check does
// not invent a restriction the user does not have.
//
// An IPv4-mapped IPv6 address is compared as its IPv4 address. A zone is ignored, because it
// is not part of the prefix that was stored and netip treats a zoned address as outside every
// prefix.
func Allowed(addr netip.Addr, prefixes []netip.Prefix) bool {
	if len(prefixes) == 0 {
		return true
	}
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap()
	if addr.Zone() != "" {
		addr = addr.WithZone("")
	}
	for _, p := range prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
