package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
)

// deniedAddress is the error a waiting chat_inbox returns when the source address leaves the
// user's allow list. The design states the opening and leaves the rest of the sentence to the
// implementation (see tools.errAddressDenied).
func deniedAddress(addr string) string {
	return "your address is no longer allowed for this user: " + addr + ". " +
		"Tell the user to ask the server administrator to allow this address (agents-watercooler-mcp user allow-from)."
}

// headerRoundTripper sends a bearer token and one X-Forwarded-For value on every request.
type headerRoundTripper struct {
	token string
	xff   string
}

func (h headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	if h.token != "" {
		req.Header.Set("Authorization", "Bearer "+h.token)
	}
	if h.xff != "" {
		req.Header.Set("X-Forwarded-For", h.xff)
	}
	return http.DefaultTransport.RoundTrip(req)
}

// connectForwarded connects as token, presenting xff to a server that trusts the test peer.
func connectForwarded(t *testing.T, endpoint, token, xff string) *mcp.ClientSession {
	t.Helper()
	cs, err := testutil.NewClient(nil).Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: &http.Client{Transport: headerRoundTripper{token: token, xff: xff}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// proxyServer serves a loopback server that trusts its own peer, so a test can choose the
// source address with X-Forwarded-For. Waiting chat_inbox calls recheck that address.
func proxyServer(t *testing.T, interval time.Duration) (*Server, Session, string) {
	t.Helper()
	cfg := config.Default()
	cfg.InboxWaitMax = 10 * time.Second
	cfg.TrustedProxies = []netip.Prefix{
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("::1/128"),
	}
	s, sess := newServerWith(t, cfg)
	s.d.TokenCheckInterval = interval
	hs := httptest.NewServer(Handler(s, sess))
	t.Cleanup(hs.Close)
	return s, sess, hs.URL
}

// allowUser replaces the allow list of name. No addresses clears it.
func allowUser(t *testing.T, sess Session, name string, sources ...string) {
	t.Helper()
	if _, err := sess.Store.SetAllowedSources(context.Background(), name, sources); err != nil {
		t.Fatal(err)
	}
}

// A waiting chat_inbox ends with the address error soon after its source leaves the allow
// list. The check is the interval, and the call returns no messages.
func TestWaitingInboxEndsWhenAddressLeavesAllowList(t *testing.T) {
	s, sess, base := proxyServer(t, 50*time.Millisecond)
	token := newUser(t, sess, "alice")
	allowUser(t, sess, "alice", "192.0.2.0/24")
	a := connectForwarded(t, base+MCPPath, token, "192.0.2.8")
	testutil.Call[joined](t, a, "watercooler_join", map[string]any{"name": "a"})
	ch := callAsync(context.Background(), a, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	allowUser(t, sess, "alice", "198.51.100.0/24")
	res := receive(t, ch)
	if !res.IsError || testutil.Text(res) != deniedAddress("192.0.2.8") || res.StructuredContent != nil {
		t.Errorf("waiting call: error %v text %q structured %v", res.IsError, testutil.Text(res), res.StructuredContent)
	}
	waitingCalls(t, s, 0)
}

// A message that arrives after the address left the list is not handed to the waiting call.
// The interval is long, so only the check on wake-up can catch it, and the message stays unread.
func TestDeniedAddressReceivesNoMessage(t *testing.T) {
	s, sess, base := proxyServer(t, time.Hour)
	token := newUser(t, sess, "alice")
	allowUser(t, sess, "alice", "192.0.2.0/24")
	a := connectForwarded(t, base+MCPPath, token, "192.0.2.8")
	testutil.Call[joined](t, a, "watercooler_join", map[string]any{"name": "a"})
	ch := callAsync(context.Background(), a, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	allowUser(t, sess, "alice", "198.51.100.0/24")

	// bob has no allow list, so the loopback peer is accepted, and can reach alice.
	bob := newUser(t, sess, "bob")
	b, err := testutil.ConnectToken(t, base+MCPPath, bob)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Call[joined](t, b, "watercooler_join", map[string]any{"name": "b"})
	testutil.Call[sent](t, b, "chat_send", map[string]any{"to": "alice/a", "scope": "shared", "body": "after the change"})
	res := receive(t, ch)
	if !res.IsError || testutil.Text(res) != deniedAddress("192.0.2.8") {
		t.Fatalf("waiting call: %q", testutil.Text(res))
	}

	allowUser(t, sess, "alice", "192.0.2.0/24")
	again := connectForwarded(t, base+MCPPath, token, "192.0.2.8")
	if j := testutil.Call[joined](t, again, "watercooler_join", map[string]any{"name": "a"}); !j.Resumed || unreadOf(t, j.Unread) != 1 {
		t.Fatalf("joined again: %+v", j)
	}
	in := testutil.Call[inbox](t, again, "chat_inbox", nil)
	if len(in.Messages) != 1 || in.Messages[0].Body != "after the change" {
		t.Errorf("inbox: %+v", in)
	}
}

// An address that stays allowed, and a list cleared while the call waits, do not end the wait.
func TestAllowedAddressKeepsTheWait(t *testing.T) {
	s, sess, base := proxyServer(t, 20*time.Millisecond)
	token := newUser(t, sess, "alice")
	allowUser(t, sess, "alice", "192.0.2.0/24")
	a := connectForwarded(t, base+MCPPath, token, "192.0.2.8")
	testutil.Call[joined](t, a, "watercooler_join", map[string]any{"name": "a"})
	bob := newUser(t, sess, "bob")
	b, err := testutil.ConnectToken(t, base+MCPPath, bob)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Call[joined](t, b, "watercooler_join", map[string]any{"name": "b"})

	ch := callAsync(context.Background(), a, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	time.Sleep(200 * time.Millisecond) // several checks pass
	testutil.Call[sent](t, b, "chat_send", map[string]any{"to": "alice/a", "scope": "shared", "body": "still allowed"})
	if res := receive(t, ch); res.IsError || !strings.Contains(testutil.Text(res), "still allowed") {
		t.Errorf("allowed address: %s", testutil.Text(res))
	}

	ch = callAsync(context.Background(), a, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	allowUser(t, sess, "alice") // any address
	time.Sleep(200 * time.Millisecond)
	testutil.Call[sent](t, b, "chat_send", map[string]any{"to": "alice/a", "scope": "shared", "body": "list cleared"})
	if res := receive(t, ch); res.IsError || !strings.Contains(testutil.Text(res), "list cleared") {
		t.Errorf("cleared list: %s", testutil.Text(res))
	}
}

// An IPv4-mapped source is the IPv4 address in the error.
func TestWaitingInboxReportsUnmappedAddress(t *testing.T) {
	s, sess, base := proxyServer(t, 50*time.Millisecond)
	token := newUser(t, sess, "alice")
	allowUser(t, sess, "alice", "192.0.2.0/24")
	a := connectForwarded(t, base+MCPPath, token, "::ffff:192.0.2.9")
	testutil.Call[joined](t, a, "watercooler_join", map[string]any{"name": "a"})
	ch := callAsync(context.Background(), a, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	allowUser(t, sess, "alice", "198.51.100.0/24")
	res := receive(t, ch)
	if !res.IsError || testutil.Text(res) != deniedAddress("192.0.2.9") || strings.Contains(testutil.Text(res), "ffff") {
		t.Errorf("waiting call: %q", testutil.Text(res))
	}
}
