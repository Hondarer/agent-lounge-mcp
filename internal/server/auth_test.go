package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
)

// tokenServer serves a server with cfg over HTTP and returns its base URL and the session.
func tokenServer(t *testing.T, cfg config.Config) (string, Session) {
	t.Helper()
	s, sess := newServerWith(t, cfg)
	hs := httptest.NewServer(Handler(s, sess))
	t.Cleanup(hs.Close)
	return hs.URL, sess
}

// newUser adds a user and returns its token.
func newUser(t *testing.T, sess Session, name string) string {
	t.Helper()
	token, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sess.Store.AddUser(context.Background(), name, auth.Hash(token), time.Time{}); err != nil {
		t.Fatal(err)
	}
	return token
}

// post sends a raw MCP initialize request and returns the response status, the
// WWW-Authenticate header and the body. header values are added to the request.
func post(t *testing.T, base string, header map[string]string) (int, string, string) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}`
	req, err := http.NewRequest(http.MethodPost, base+MCPPath, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range header {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header.Get("WWW-Authenticate"), string(b)
}

// Configurations that require a token, one per condition.
func tokenRequiredConfigs() map[string]config.Config {
	remote := config.Default()
	remote.Listen, remote.AllowRemote = "0.0.0.0:0", true
	proxied := config.Default()
	proxied.AllowedHosts = []string{"watercooler.example.com"}
	required := config.Default()
	required.RequireToken = true
	return map[string]config.Config{"--listen non-loopback": remote, "--allowed-host": proxied, "--require-token": required}
}

// Every row of the per-request decision, with and without a required token.
func TestAuthenticationDecision(t *testing.T) {
	configs := tokenRequiredConfigs()
	configs["default (loopback, no token required)"] = config.Default()
	for name, cfg := range configs {
		t.Run(name, func(t *testing.T) {
			base, sess := tokenServer(t, cfg)
			token := newUser(t, sess, "alice")
			other, _ := auth.NewToken() // well formed, of no user

			// A valid token: its user.
			cs, err := testutil.ConnectToken(t, base+MCPPath, token)
			if err != nil {
				t.Fatalf("valid token: %v", err)
			}
			if j := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "a"}); j.User != "alice" {
				t.Errorf("valid token: user %q", j.User)
			}

			// No token: local, or 401 with the challenge when a token is required.
			status, challenge, body := post(t, base, nil)
			if cfg.TokenRequired() {
				if status != http.StatusUnauthorized || challenge != "Bearer" || !strings.Contains(body, "requires a token") {
					t.Errorf("no token: %d %q %q", status, challenge, body)
				}
				if _, err := testutil.ConnectToken(t, base+MCPPath, ""); err == nil {
					t.Error("a client without a token connected")
				}
			} else {
				if status != http.StatusOK {
					t.Errorf("no token: %d %q", status, body)
				}
				cs := testutil.ConnectHTTP(t, base+MCPPath)
				if j := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "a"}); j.User != "local" {
					t.Errorf("no token: user %q", j.User)
				}
			}

			// An invalid token, or another form: 401 always, never local.
			for _, h := range []string{"Bearer " + other, "Bearer not-a-token", "Basic YWxpY2U6eA==", "Bearer", token} {
				status, challenge, body := post(t, base, map[string]string{"Authorization": h})
				if status != http.StatusUnauthorized || !strings.HasPrefix(challenge, "Bearer") || !strings.Contains(body, "not valid") {
					t.Errorf("Authorization %.12q...: %d %q %q", h, status, challenge, body)
				}
				if strings.Contains(body, token) || strings.Contains(body, other) {
					t.Error("the response quotes the token")
				}
				// The body is one sentence.
				if strings.Count(strings.TrimSpace(body), ". ") != 0 {
					t.Errorf("body is more than one sentence: %q", body)
				}
			}
			if _, err := testutil.ConnectToken(t, base+MCPPath, other); err == nil {
				t.Error("a client with a wrong token connected")
			}

			// /healthz needs no token.
			res, err := http.Get(base + HealthPath)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Errorf("/healthz: %d", res.StatusCode)
			}
		})
	}
}

// A token of the previous prefix has the length of a current token. Its hash is stored, and
// this server does not require a token, so the 401 shows that the form is checked before the
// lookup: a lookup would accept it, and it must not fall back to local either.
func TestOldPrefixRejected(t *testing.T) {
	base, sess := tokenServer(t, config.Default())
	fresh, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	old := "alm_" + fresh[len(auth.TokenPrefix):]
	if len(old) != auth.TokenLen || auth.WellFormed(old) {
		t.Fatalf("old prefix token %q", old)
	}
	if _, err := sess.Store.AddUser(context.Background(), "legacy", auth.Hash(old), time.Time{}); err != nil {
		t.Fatal(err)
	}
	status, challenge, body := post(t, base, map[string]string{"Authorization": "Bearer " + old})
	if status != http.StatusUnauthorized || challenge != `Bearer error="invalid_token"` || !strings.Contains(body, "not valid") {
		t.Errorf("old prefix: %d %q %q", status, challenge, body)
	}
	if strings.Contains(body, old) || strings.Contains(body, fresh) {
		t.Error("the response quotes the token")
	}
}

// The "Bearer" literal header (no token) is malformed, and so is a token alone; both are in
// the loop above. This checks that the missing-token body is one sentence too.
func TestUnauthorizedBodies(t *testing.T) {
	for _, msg := range []string{msgTokenMissing, msgTokenInvalid} {
		if strings.Count(msg, ". ") != 0 || !strings.HasSuffix(msg, ".") {
			t.Errorf("not one sentence: %q", msg)
		}
	}
}

// Rotating the token or removing the user rejects the next request of a connection.
func TestRotateAndRemoveTakeEffect(t *testing.T) {
	base, sess := tokenServer(t, config.Default())
	ctx := context.Background()
	token := newUser(t, sess, "alice")
	cs, err := testutil.ConnectToken(t, base+MCPPath, token)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "a"})

	fresh, _ := auth.NewToken()
	if err := sess.Store.RotateToken(ctx, "alice", auth.Hash(fresh), time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := cs.ListTools(ctx, nil); err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Errorf("a call with the rotated token: %v", err)
	}
	if status, _, _ := post(t, base, map[string]string{"Authorization": "Bearer " + token}); status != http.StatusUnauthorized {
		t.Errorf("old token after rotate: %d", status)
	}
	cs2, err := testutil.ConnectToken(t, base+MCPPath, fresh)
	if err != nil {
		t.Fatalf("new token: %v", err)
	}
	// The user and its session stay: joining continues it.
	if j := testutil.Call[joined](t, cs2, "watercooler_join", map[string]any{"name": "a"}); j.User != "alice" || !j.Resumed {
		t.Errorf("after rotate: %+v", j)
	}

	if _, err := sess.Store.RemoveUser(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := cs2.ListTools(ctx, nil); err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Errorf("a call of a removed user: %v", err)
	}
	if status, _, _ := post(t, base, map[string]string{"Authorization": "Bearer " + fresh}); status != http.StatusUnauthorized {
		t.Errorf("token of a removed user: %d", status)
	}
}

// The three Host check configurations; cross-origin browser requests are rejected in all.
func TestHostCheck(t *testing.T) {
	remote := config.Default()
	remote.Listen, remote.AllowRemote = "0.0.0.0:0", true
	proxied := config.Default()
	proxied.AllowedHosts = []string{"watercooler.example.com", "[2001:db8::1]"}
	for _, tc := range []struct {
		name     string
		cfg      config.Config
		accepted []string
		rejected []string
	}{
		{"default", config.Default(), []string{"localhost:7788", "127.0.0.1:7788", "[::1]:7788", "LOCALHOST"},
			[]string{"watercooler.example.com", "evil.example:7788", "192.0.2.1:7788"}},
		{"--allowed-host", proxied, []string{"localhost:7788", "watercooler.example.com", "Watercooler.Example.com:443", "[2001:db8::1]:7788"},
			[]string{"evil.example", "example.com"}},
		{"--allow-remote", remote, []string{"localhost:7788", "192.0.2.1:7788", "anything.example"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, sess := tokenServer(t, tc.cfg)
			token := newUser(t, sess, "alice")
			auth := map[string]string{"Authorization": "Bearer " + token}
			for _, host := range tc.accepted {
				auth["Host"] = host
				if status, _, body := post(t, base, auth); status != http.StatusOK {
					t.Errorf("Host %s: %d %q", host, status, body)
				}
			}
			for _, host := range tc.rejected {
				auth["Host"] = host
				if status, _, _ := post(t, base, auth); status != http.StatusForbidden {
					t.Errorf("Host %s: %d, want 403", host, status)
				}
			}
			// Cross-origin browser requests are rejected, with a valid token too.
			delete(auth, "Host")
			auth["Origin"] = "https://example.com"
			auth["Sec-Fetch-Site"] = "cross-site"
			if status, _, _ := post(t, base, auth); status != http.StatusForbidden {
				t.Errorf("cross-origin request: %d, want 403", status)
			}
		})
	}
}

// An allow list is checked after the token names a user. The direct peer is the source when
// no trusted proxy is configured, so a forwarded header cannot choose an address. A user
// with no list, and the user local, are accepted from the same peer.
func TestSourceRestriction(t *testing.T) {
	logged := &bytes.Buffer{}
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	base, sess := tokenServer(t, config.Default())
	ctx := context.Background()
	token := newUser(t, sess, "alice")
	if _, err := sess.Store.SetAllowedSources(ctx, "alice", []string{"192.0.2.0/24"}); err != nil {
		t.Fatal(err)
	}
	logged.Reset()
	status, challenge, body := post(t, base, map[string]string{
		"Authorization":   "Bearer " + token,
		"X-Forwarded-For": "192.0.2.5",
	})
	want := fmt.Sprintf(msgSourceRejected, "alice", "127.0.0.1") + "\n"
	if status != http.StatusForbidden || challenge != "" || body != want {
		t.Errorf("direct peer: %d %q %q", status, challenge, body)
	}
	if line := logged.String(); !strings.Contains(line, "user alice is not allowed to connect from 127.0.0.1") || strings.Contains(line, token) {
		t.Errorf("log = %q", line)
	}

	// A token that names nobody is still 401. The allow list is not consulted.
	other, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	status, challenge, body = post(t, base, map[string]string{"Authorization": "Bearer " + other})
	if status != http.StatusUnauthorized || challenge != `Bearer error="invalid_token"` {
		t.Errorf("unknown token: %d %q %q", status, challenge, body)
	}

	home := newUser(t, sess, "home")
	if _, err := sess.Store.SetAllowedSources(ctx, "home", []string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	logged.Reset()
	if status, _, body := post(t, base, map[string]string{"Authorization": "Bearer " + home}); status != http.StatusOK {
		t.Errorf("listed loopback: %d %q", status, body)
	}
	if strings.Contains(logged.String(), "rejected a request") {
		t.Errorf("an allowed request was rejected: %s", logged.String())
	}

	open := newUser(t, sess, "bob")
	if status, _, body := post(t, base, map[string]string{"Authorization": "Bearer " + open}); status != http.StatusOK {
		t.Errorf("unrestricted: %d %q", status, body)
	}

	logged.Reset()
	if status, _, body := post(t, base, map[string]string{"X-Forwarded-For": "198.51.100.1"}); status != http.StatusOK {
		t.Errorf("local: %d %q", status, body)
	}
	if strings.Contains(logged.String(), "rejected a request") {
		t.Errorf("local was rejected: %s", logged.String())
	}

	proxied := config.Default()
	proxied.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	base, sess = tokenServer(t, proxied)
	ctx = context.Background()
	token = newUser(t, sess, "alice")
	if _, err := sess.Store.SetAllowedSources(ctx, "alice", []string{"192.0.2.0/24"}); err != nil {
		t.Fatal(err)
	}
	logged.Reset()
	if status, _, body := post(t, base, map[string]string{
		"Authorization":   "Bearer " + token,
		"X-Forwarded-For": "192.0.2.55",
	}); status != http.StatusOK {
		t.Errorf("allowed through a proxy: %d %q", status, body)
	}
	if strings.Contains(logged.String(), "rejected a request") {
		t.Errorf("an allowed request was rejected: %s", logged.String())
	}

	logged.Reset()
	status, challenge, body = post(t, base, map[string]string{
		"Authorization":   "Bearer " + token,
		"X-Forwarded-For": "198.51.100.1",
	})
	want = fmt.Sprintf(msgSourceRejected, "alice", "198.51.100.1") + "\n"
	if status != http.StatusForbidden || challenge != "" || body != want {
		t.Errorf("forwarded address: %d %q %q", status, challenge, body)
	}
	if strings.Contains(body, "127.0.0.1") || strings.Contains(logged.String(), token) ||
		!strings.Contains(logged.String(), "user alice is not allowed to connect from 198.51.100.1") {
		t.Errorf("body or log: %q %q", body, logged.String())
	}

	// A value read on the way that is not an address makes the source unknown. The client
	// must not turn the source into the proxy's own address, even when the user may connect
	// from the proxy's address (a CLI on the server machine).
	narrow := newUser(t, sess, "cara")
	if _, err := sess.Store.SetAllowedSources(ctx, "cara", []string{"192.0.2.8", "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	status, _, body = post(t, base, map[string]string{
		"Authorization":   "Bearer " + narrow,
		"X-Forwarded-For": "192.0.2.8, nope",
	})
	want = fmt.Sprintf(msgSourceRejected, "cara", "unknown") + "\n"
	if status != http.StatusForbidden || body != want {
		t.Errorf("malformed header: %d %q", status, body)
	}
	// A client-written broken value left of the address the proxy appended is not read.
	if status, _, body := post(t, base, map[string]string{
		"Authorization":   "Bearer " + narrow,
		"X-Forwarded-For": "nope, 198.51.100.7",
	}); status != http.StatusForbidden || body != fmt.Sprintf(msgSourceRejected, "cara", "198.51.100.7")+"\n" {
		t.Errorf("forged left value: %d %q", status, body)
	}

	mapped := newUser(t, sess, "dave")
	if _, err := sess.Store.SetAllowedSources(ctx, "dave", []string{"192.0.2.9"}); err != nil {
		t.Fatal(err)
	}
	if status, _, body := post(t, base, map[string]string{
		"Authorization":   "Bearer " + mapped,
		"X-Forwarded-For": "::ffff:192.0.2.9",
	}); status != http.StatusOK {
		t.Errorf("mapped address allowed: %d %q", status, body)
	}
	if _, err := sess.Store.SetAllowedSources(ctx, "dave", []string{"198.51.100.0/24"}); err != nil {
		t.Fatal(err)
	}
	logged.Reset()
	status, _, body = post(t, base, map[string]string{
		"Authorization":   "Bearer " + mapped,
		"X-Forwarded-For": "::ffff:192.0.2.9",
	})
	want = fmt.Sprintf(msgSourceRejected, "dave", "192.0.2.9") + "\n"
	if status != http.StatusForbidden || body != want {
		t.Errorf("mapped address denied: %d %q", status, body)
	}
	if strings.Contains(logged.String(), "ffff") {
		t.Errorf("log keeps the mapped form: %s", logged.String())
	}

	logged.Reset()
	if status, _, body := post(t, base, map[string]string{"X-Forwarded-For": "198.51.100.9"}); status != http.StatusOK {
		t.Errorf("local behind a proxy: %d %q", status, body)
	}
	if strings.Contains(logged.String(), "rejected a request") {
		t.Errorf("local behind a proxy was rejected: %s", logged.String())
	}
}

// An IPv6 direct peer is the source when no trusted proxy is configured. A list that
// contains ::1 accepts the connection; a list that does not is rejected with that address.
func TestIPv6DirectPeerAllowList(t *testing.T) {
	ln, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback is unavailable: %v", err)
	}
	s, sess := newServerWith(t, config.Default())
	hs := &httptest.Server{
		Listener: ln,
		Config:   &http.Server{Handler: Handler(s, sess)},
	}
	hs.Start()
	t.Cleanup(hs.Close)

	ctx := context.Background()
	allowed := newUser(t, sess, "ada")
	if _, err := sess.Store.SetAllowedSources(ctx, "ada", []string{"::1/128"}); err != nil {
		t.Fatal(err)
	}
	denied := newUser(t, sess, "bob")
	if _, err := sess.Store.SetAllowedSources(ctx, "bob", []string{"192.0.2.0/24"}); err != nil {
		t.Fatal(err)
	}

	if status, _, body := post(t, hs.URL, map[string]string{"Authorization": "Bearer " + allowed}); status != http.StatusOK {
		t.Fatalf("::1 allowed: %d %q", status, body)
	}
	status, challenge, body := post(t, hs.URL, map[string]string{"Authorization": "Bearer " + denied})
	want := fmt.Sprintf(msgSourceRejected, "bob", "::1") + "\n"
	if status != http.StatusForbidden || challenge != "" || body != want {
		t.Errorf("::1 denied: %d %q %q", status, challenge, body)
	}
	if strings.Contains(body, allowed) || strings.Contains(body, denied) {
		t.Errorf("the body names a token: %q", body)
	}
}
