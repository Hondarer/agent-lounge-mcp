package netsrc

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	canonical := func(values ...string) []string {
		t.Helper()
		got, err := Normalize(values)
		if err != nil {
			t.Fatalf("Normalize(%q): %v", values, err)
		}
		out := make([]string, len(got))
		for i, p := range got {
			out[i] = p.String()
		}
		return out
	}

	// Addresses become host prefixes; a CIDR is masked; case is folded. The order is the
	// lexicographic order of that text, not the order of the input.
	if got := canonical("fd00::/8", "192.168.10.5", "::1"); !slices.Equal(got, []string{"192.168.10.5/32", "::1/128", "fd00::/8"}) {
		t.Errorf("basic = %v", got)
	}
	if got := canonical("FD00:0:0:0::/8", "10.1.2.3/8"); !slices.Equal(got, []string{"10.0.0.0/8", "fd00::/8"}) {
		t.Errorf("masked and folded = %v", got)
	}
	// Host bits are cleared, so two writings of one network are one entry.
	if got := canonical("192.168.10.9/24", "192.168.10.1/24"); !slices.Equal(got, []string{"192.168.10.0/24"}) {
		t.Errorf("masked = %v", got)
	}
	// The same address written as IPv4, as a host prefix, and as a mapped IPv6 address.
	if got := canonical("192.168.10.5", "192.168.10.5/32", "::ffff:192.168.10.5", "::FFFF:192.168.10.5"); !slices.Equal(got, []string{"192.168.10.5/32"}) {
		t.Errorf("mapped address = %v", got)
	}
	// A prefix that lies inside the mapped range is the IPv4 network it names.
	if got := canonical("::ffff:192.168.10.0/120", "192.168.10.9/24"); !slices.Equal(got, []string{"192.168.10.0/24"}) {
		t.Errorf("mapped prefix = %v", got)
	}
	if got := canonical("::ffff:0:0/96"); !slices.Equal(got, []string{"0.0.0.0/0"}) {
		t.Errorf("mapped /96 = %v", got)
	}
	// A shorter IPv6 prefix that contains mapped addresses overlaps ::ffff:0:0/96 only in part.
	// The error quotes the text that was passed.
	for _, bad := range []string{"::ffff:192.168.10.5/32", "::/0", "::/1", "::/32", "::/80", "::ffff:0:0/95"} {
		_, err := Normalize([]string{bad})
		if err == nil || err.Error() != fmt.Sprintf("invalid address or network %q", bad) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	// The same widths that do not contain mapped addresses stay, and so does an IPv4 default route.
	if got := canonical("0.0.0.0/0", "8000::/1", "::/96", "2001:db8::/32"); !slices.Equal(got, []string{"0.0.0.0/0", "2001:db8::/32", "8000::/1", "::/96"}) {
		t.Errorf("outside the mapped range = %v", got)
	}
	if got := canonical(); len(got) != 0 {
		t.Errorf("empty = %v", got)
	}

	// Repeating one address, however it is written, stays one entry.
	var repeated []string
	for range MaxSources + 10 {
		repeated = append(repeated, "10.0.0.1", "::ffff:10.0.0.1")
	}
	if got := canonical(repeated...); !slices.Equal(got, []string{"10.0.0.1/32"}) {
		t.Errorf("repeated = %v", got)
	}

	max := sourceIPs(MaxSources)
	if got := canonical(max...); len(got) != MaxSources {
		t.Errorf("at the limit: %d prefixes", len(got))
	}
	if _, err := Normalize(append(append([]string{}, max...), "10.2.0.1")); !errors.Is(err, ErrTooManySources) {
		t.Errorf("over the limit: %v", err)
	}
	// A duplicate of an address already present does not push the set over the limit.
	if got := canonical(append(append([]string{}, max...), max[0])...); len(got) != MaxSources {
		t.Errorf("duplicate past the limit: %d prefixes", len(got))
	}
	// A value that is not an address is reported even when the list is also too long.
	over := append(sourceIPs(MaxSources+1), "nope")
	if _, err := Normalize(over); err == nil || !strings.Contains(err.Error(), "invalid address") || errors.Is(err, ErrTooManySources) {
		t.Errorf("invalid past the limit: %v", err)
	}

	for _, bad := range []string{"", "localhost", "192.168.10.5:80", "[::1]", "192.168.10.0/33", "::1/129", "any", "fe80::1%eth0", " 10.0.0.1"} {
		if _, err := Normalize([]string{"10.0.0.1", bad}); err == nil || !strings.Contains(err.Error(), "invalid address or network") {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestAllowed(t *testing.T) {
	prefixes, err := Normalize([]string{"192.168.10.0/24", "fd00::/8", "::1"})
	if err != nil {
		t.Fatal(err)
	}
	allows := func(addr string, set []netip.Prefix, want bool) {
		t.Helper()
		if got := Allowed(netip.MustParseAddr(addr), set); got != want {
			t.Errorf("Allowed(%s) = %v, want %v", addr, got, want)
		}
	}
	allows("192.168.10.5", prefixes, true)
	allows("::ffff:192.168.10.5", prefixes, true) // a mapped source is the IPv4 address it carries
	allows("192.168.11.1", prefixes, false)
	allows("fd00::1", prefixes, true)
	allows("::1", prefixes, true)
	allows("2001:db8::1", prefixes, false)
	allows("fe80::1%eth0", []netip.Prefix{netip.MustParsePrefix("fe80::/10")}, true)

	// No rows: every address is allowed. A non-empty set does not allow an invalid address.
	allows("192.0.2.1", nil, true)
	if Allowed(netip.Addr{}, prefixes) {
		t.Error("an invalid address matched a non-empty set")
	}
	if !Allowed(netip.Addr{}, nil) {
		t.Error("an empty set rejected an invalid address")
	}

	// A mapped source is matched as IPv4, so the IPv6 default route does not cover it and
	// the IPv4 default route does.
	allows("::ffff:192.0.2.1", []netip.Prefix{netip.MustParsePrefix("::/0")}, false)
	allows("::ffff:192.0.2.1", []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")}, true)
	allows("192.0.2.1", []netip.Prefix{netip.MustParsePrefix("::/0")}, false)
	allows("2001:db8::1", []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")}, false)
}

// sourceIPs returns n distinct IPv4 addresses, starting at 10.1.0.0.
func sourceIPs(n int) []string {
	out := make([]string, n)
	for i := range n {
		out[i] = fmt.Sprintf("10.1.%d.%d", i/256, i%256)
	}
	return out
}
