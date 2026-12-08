package tools

import (
	"net/netip"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// The source address rides in the token information a tool call already receives. The hash
// stays there too, and the token itself does not.
func TestTokenInfoCarriesSource(t *testing.T) {
	u := store.User{ID: 7, Name: "alice", CreatedAt: time.UnixMilli(1000)}
	source := netip.MustParseAddr("192.0.2.9")
	info := TokenInfo(u, "hash", source)
	if info.Extra[sourceKey] != source {
		t.Errorf("source = %v", info.Extra[sourceKey])
	}
	if info.Extra[tokenHashKey] != "hash" {
		t.Errorf("hash = %v", info.Extra[tokenHashKey])
	}
	got, ok := info.Extra[userInfoKey].(store.User)
	if !ok || got.Name != "alice" {
		t.Errorf("user = %v", info.Extra[userInfoKey])
	}
}
