package server

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
)

// requestSource is the address an allow list is checked against.
//
// It is the direct peer (r.RemoteAddr). A trusted proxy may instead name the client in
// X-Forwarded-For: every such header is joined with commas, in the order received, and read
// one value at a time from the right, because the client can write any value to the left of
// what the proxy appends. The first value that is not itself a trusted proxy is the source,
// and the values to its left are not read. When every value is a trusted proxy, the leftmost
// one is. A header that is missing or blank keeps the direct peer. A value read on the way
// that is not an address (a port, a name, an empty entry) makes the source unknown (the zero
// address), which a non-empty allow list rejects: a client must not be able to turn the
// source into the proxy's own address by writing a broken value. The Forwarded header
// (RFC 7239) is not read. With no trusted proxy configured, the header is ignored.
func requestSource(r *http.Request, trusted []netip.Prefix) netip.Addr {
	return clientSource(peerAddr(r.RemoteAddr), r.Header.Values("X-Forwarded-For"), trusted)
}

// clientSource applies the rule of requestSource to an already parsed peer and the raw
// X-Forwarded-For values. Addresses are compared in canonical form: IPv4-mapped IPv6 is
// IPv4, and a zone is dropped, so they match the prefixes user allow-from stores.
func clientSource(peer netip.Addr, forwardedFor []string, trusted []netip.Prefix) netip.Addr {
	peer = canonicalAddr(peer)
	if len(trusted) == 0 || !netsrc.Allowed(peer, trusted) {
		return peer
	}
	joined := strings.Join(forwardedFor, ",")
	if strings.TrimSpace(joined) == "" {
		return peer
	}
	parts := strings.Split(joined, ",")
	var leftmost netip.Addr
	for i := len(parts) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
		if err != nil {
			return netip.Addr{}
		}
		addr = canonicalAddr(addr)
		if !netsrc.Allowed(addr, trusted) {
			return addr
		}
		leftmost = addr
	}
	return leftmost
}

// peerAddr reads the address of a TCP peer (host:port, or a bare address). An unreadable
// value is the zero address. A non-empty allow list rejects it, and sourceText prints it
// as "unknown".
func peerAddr(remote string) netip.Addr {
	host := remote
	if h, _, err := net.SplitHostPort(remote); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return canonicalAddr(addr)
}

// canonicalAddr is the form an address is compared and reported in.
func canonicalAddr(addr netip.Addr) netip.Addr {
	if !addr.IsValid() {
		return netip.Addr{}
	}
	addr = addr.Unmap()
	if addr.Zone() != "" {
		addr = addr.WithZone("")
	}
	return addr
}

// sourceText is the address as the 403 body and the rejection log show it.
func sourceText(addr netip.Addr) string {
	if !addr.IsValid() {
		return "unknown"
	}
	return addr.String()
}
