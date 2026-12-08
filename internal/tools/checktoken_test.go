package tools

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// checkToken reads the allow list as it is now, not the copy attached when the request was
// accepted. A waiting chat_inbox calls it at the check interval and when a message wakes it.
func TestCheckTokenRechecksAllowList(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "watercooler.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, err := st.AddUser(ctx, "alice", "hash-alice", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetAllowedSources(ctx, "alice", []string{"192.0.2.0/24"}); err != nil {
		t.Fatal(err)
	}
	d := &Deps{Store: st}
	call := func(hash string, source netip.Addr) error {
		return d.checkToken(ctx, &mcp.CallToolRequest{Extra: &mcp.RequestExtra{
			TokenInfo: TokenInfo(store.User{}, hash, source),
		}})
	}
	outside := netip.MustParseAddr("198.51.100.9")
	inside := netip.MustParseAddr("192.0.2.8")
	if err := call("hash-alice", outside); err == nil || err.Error() != errAddressDenied(outside).Error() {
		t.Errorf("outside: %v", err)
	}
	if got := errAddressDenied(outside).Error(); got != "your address is no longer allowed for this user: 198.51.100.9. "+
		"Tell the user to ask the server administrator to allow this address (agents-watercooler-mcp user allow-from)." {
		t.Errorf("sentence: %q", got)
	}
	if err := call("hash-alice", inside); err != nil {
		t.Errorf("inside: %v", err)
	}
	// Allowed compares an IPv4-mapped address as its IPv4 address.
	if err := call("hash-alice", netip.MustParseAddr("::ffff:192.0.2.8")); err != nil {
		t.Errorf("mapped: %v", err)
	}
	if _, err := st.SetAllowedSources(ctx, "alice", nil); err != nil {
		t.Fatal(err)
	}
	if err := call("hash-alice", outside); err != nil {
		t.Errorf("cleared list: %v", err)
	}
	if _, err := st.SetAllowedSources(ctx, "alice", []string{"192.0.2.0/24"}); err != nil {
		t.Fatal(err)
	}
	// A request that carries no source is not checked against the list. The zero address is
	// checked, and a non-empty list rejects it as unknown.
	info := TokenInfo(store.User{}, "hash-alice", outside)
	delete(info.Extra, sourceKey)
	if err := d.checkToken(ctx, &mcp.CallToolRequest{Extra: &mcp.RequestExtra{TokenInfo: info}}); err != nil {
		t.Errorf("no source: %v", err)
	}
	if err := call("hash-alice", netip.Addr{}); err == nil || err.Error() != errAddressDenied(netip.Addr{}).Error() {
		t.Errorf("unknown: %v", err)
	}
	if got := errAddressDenied(netip.Addr{}).Error(); got != "your address is no longer allowed for this user: unknown. "+
		"Tell the user to ask the server administrator to allow this address (agents-watercooler-mcp user allow-from)." {
		t.Errorf("unknown sentence: %q", got)
	}
	// No token (the user local), and a call that did not come with token information.
	if err := call("", outside); err != nil {
		t.Errorf("no token: %v", err)
	}
	if err := d.checkToken(ctx, nil); err != nil {
		t.Errorf("nil request: %v", err)
	}
	if err := call("missing", inside); !errors.Is(err, errTokenRevoked) {
		t.Errorf("revoked: %v", err)
	}
	if err := st.SetTokenExpiry(ctx, "alice", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := call("hash-alice", outside); !errors.Is(err, errTokenExpired) {
		t.Errorf("expired: %v", err)
	}
}
