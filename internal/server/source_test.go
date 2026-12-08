package server

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientSource(t *testing.T) {
	addr := netip.MustParseAddr
	prefix := netip.MustParsePrefix
	loop := prefix("127.0.0.1/32")
	ten := prefix("10.0.0.0/8")
	fd := prefix("fd00::/8")
	peer := addr("127.0.0.1")
	var unknown netip.Addr

	for _, tc := range []struct {
		name    string
		peer    netip.Addr
		xff     []string
		trusted []netip.Prefix
		want    netip.Addr
	}{
		{name: "no proxy configured", peer: peer, xff: []string{"192.0.2.5"}, want: peer},
		{name: "untrusted peer", peer: addr("192.0.2.9"), xff: []string{"198.51.100.2"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.9")},
		{name: "trusted peer, no header", peer: peer, trusted: []netip.Prefix{loop}, want: peer},
		{name: "trusted peer, one value", peer: peer, xff: []string{"192.0.2.5"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.5")},
		{name: "one value that is itself trusted", peer: peer, xff: []string{"10.2.2.2"}, trusted: []netip.Prefix{loop, ten}, want: addr("10.2.2.2")},
		{name: "walk from the right", peer: peer, xff: []string{"10.9.9.9, 192.168.10.5"}, trusted: []netip.Prefix{loop}, want: addr("192.168.10.5")},
		{name: "several proxies", peer: peer, xff: []string{"192.0.2.5, 10.1.1.1, 10.2.2.2"}, trusted: []netip.Prefix{loop, ten}, want: addr("192.0.2.5")},
		{name: "all trusted, leftmost", peer: peer, xff: []string{"10.1.1.1, 10.2.2.2"}, trusted: []netip.Prefix{loop, ten}, want: addr("10.1.1.1")},
		{name: "blank header", peer: peer, xff: []string{" "}, trusted: []netip.Prefix{loop}, want: peer},
		{name: "port", peer: peer, xff: []string{"192.0.2.5:80"}, trusted: []netip.Prefix{loop}, want: unknown},
		{name: "name", peer: peer, xff: []string{"client.example"}, trusted: []netip.Prefix{loop}, want: unknown},
		{name: "bad rightmost entry", peer: peer, xff: []string{"192.0.2.5, nope"}, trusted: []netip.Prefix{loop}, want: unknown},
		{name: "bad entry left of the source is not read", peer: peer, xff: []string{"nope, 192.0.2.5"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.5")},
		{name: "bad entry behind a trusted value", peer: peer, xff: []string{"nope, 10.1.1.1"}, trusted: []netip.Prefix{loop, ten}, want: unknown},
		{name: "empty entry", peer: peer, xff: []string{"192.0.2.5,"}, trusted: []netip.Prefix{loop}, want: unknown},
		{name: "spaces", peer: peer, xff: []string{" 192.0.2.5 , 10.1.1.1 "}, trusted: []netip.Prefix{loop, ten}, want: addr("192.0.2.5")},
		{name: "ipv6", peer: addr("fd00::1"), xff: []string{"2001:db8::5, fd00::2"}, trusted: []netip.Prefix{fd}, want: addr("2001:db8::5")},
		{name: "ipv6 peer that is not a proxy", peer: addr("2001:db8::1"), xff: []string{"192.0.2.5"}, trusted: []netip.Prefix{fd}, want: addr("2001:db8::1")},
		{name: "mapped peer is the proxy", peer: addr("::ffff:127.0.0.1"), xff: []string{"192.0.2.8"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.8")},
		{name: "mapped peer is not a proxy", peer: addr("::ffff:192.0.2.1"), xff: []string{"198.51.100.2"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.1")},
		{name: "mapped value", peer: peer, xff: []string{"::ffff:192.0.2.8"}, trusted: []netip.Prefix{loop}, want: addr("192.0.2.8")},
		{name: "zoned peer is not a proxy", peer: addr("fe80::1%eth0"), xff: []string{"192.0.2.5"}, trusted: []netip.Prefix{loop}, want: addr("fe80::1")},
		{name: "zoned value", peer: peer, xff: []string{"fe80::1%eth0"}, trusted: []netip.Prefix{loop}, want: addr("fe80::1")},
		{name: "two headers", peer: peer, xff: []string{"10.9.9.9, 192.0.2.8", "10.1.1.1"}, trusted: []netip.Prefix{loop, ten}, want: addr("192.0.2.8")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := clientSource(tc.peer, tc.xff, tc.trusted); got != tc.want {
				t.Errorf("source = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestRequestSource(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", nil)
	r.RemoteAddr = "127.0.0.1:5234"
	r.Header.Set("Forwarded", "for=192.0.2.9")
	r.Header.Add("X-Forwarded-For", "10.9.9.9, 192.0.2.9")
	r.Header.Add("X-Forwarded-For", "10.0.0.1")
	// 10.0.0.1 is a trusted proxy, so the walk continues and stops at 192.0.2.9.
	// Forwarded is not read.
	if got := requestSource(r, append(trusted, netip.MustParsePrefix("10.0.0.0/8"))); got != netip.MustParseAddr("192.0.2.9") {
		t.Errorf("two headers: %s", got)
	}
	r.Header.Del("X-Forwarded-For")
	if got := requestSource(r, trusted); got != netip.MustParseAddr("127.0.0.1") {
		t.Errorf("Forwarded alone: %s", got)
	}
	r.RemoteAddr = "[::ffff:192.0.2.1]:443"
	if got := requestSource(r, nil); got != netip.MustParseAddr("192.0.2.1") {
		t.Errorf("mapped peer: %s", got)
	}
	r.RemoteAddr = "[2001:db8::5]:443"
	if got := requestSource(r, trusted); got != netip.MustParseAddr("2001:db8::5") {
		t.Errorf("ipv6 peer: %s", got)
	}
	r.RemoteAddr = "not-an-address"
	if got := requestSource(r, trusted); got.IsValid() {
		t.Errorf("bad peer: %s", got)
	}
}
