package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
)

// lines collects the connection diagnostics of a server.
type lines struct {
	mu  sync.Mutex
	all []string
}

func (l *lines) logf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.all = append(l.all, fmt.Sprintf(format, args...))
}

func (l *lines) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.all, "\n")
}

func logServer(t *testing.T) (*Server, *lines) {
	t.Helper()
	cfg := config.Default()
	cfg.LogConnections = true
	s, _ := newServerWith(t, cfg)
	l := &lines{}
	s.conns.logf = l.logf
	return s, l
}

// logHTTP serves a server with --log-connections over HTTP and returns its URL and lines.
func logHTTP(t *testing.T) (string, *lines) {
	t.Helper()
	s, l := logServer(t)
	hs := httptest.NewServer(Handler(s, Session{Store: s.d.Store, LocalUser: s.d.LocalUser}))
	t.Cleanup(hs.Close)
	return hs.URL, l
}

// Without --log-connections, the server writes no connection diagnostics.
func TestConnectionLogOff(t *testing.T) {
	s, _ := newServer(t)
	if s.conns != nil {
		t.Fatal("connection log without LogConnections")
	}
}

// Each request is numbered, with its method or tool and protocol; the client when the request
// names it; and the join a tool call belongs to, by a number per key. Nothing of the tool
// arguments or results is written: no key, session name or message.
func TestConnectionLog(t *testing.T) {
	base, l := logHTTP(t)
	const v = "2025-11-25"
	rpc(t, base, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old-cli","version":"9"}}}`, nil) // 1
	rpc(t, base, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, map[string]string{"Mcp-Protocol-Version": v})                                                          // 2
	rpc(t, base, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, map[string]string{"Mcp-Protocol-Version": v})                                                                  // 3
	_, j := rawCall(t, base, v, "watercooler_join", map[string]any{"name": "secret-session-name"})                                                                                // 4
	key, _ := j.StructuredContent["session_key"].(string)
	rawCall(t, base, v, "chat_send", map[string]any{"session_key": key, "to": "nobody", "body": "secret body"}) // 5
	rawCall(t, base, v, "watercooler_who", map[string]any{"session_key": "wrong-key"})                          // 6
	rawCall(t, base, "2026-07-28", "watercooler_join", map[string]any{"name": "secret-other"})                  // 7
	body, h := rawRequest("2026-07-28", "server/discover", "", "")
	rpc(t, base, body, h) // 8

	want := strings.Join([]string{
		`request 1: initialize protocol=2025-11-25`,
		`request 1: client="old-cli" version="9"`,
		`request 3: tools/list protocol=2025-11-25`,
		`request 4: tools/call watercooler_join protocol=2025-11-25`,
		`request 4: join 1`,
		`request 5: tools/call chat_send protocol=2025-11-25`,
		`request 5: join 1`,
		`request 6: tools/call watercooler_who protocol=2025-11-25`,
		`request 7: tools/call watercooler_join protocol=2026-07-28`,
		`request 7: client="new-cli" version="1"`,
		`request 7: join 2`,
		`request 8: server/discover protocol=2026-07-28`,
		`request 8: client="new-cli" version="1"`,
	}, "\n")
	got := l.text()
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	for _, secret := range []string{"secret", key, "wrong-key", "local"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q written:\n%s", secret, got)
		}
	}
}

// The number in the internal header comes from the server: a client cannot set it.
func TestConnectionLogIgnoresClientNumber(t *testing.T) {
	base, l := logHTTP(t)
	rpc(t, base, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, map[string]string{"Mcp-Protocol-Version": "2025-11-25", requestHeader: "77"})
	if got := l.text(); got != "request 1: tools/list protocol=2025-11-25" {
		t.Errorf("got %q", got)
	}
}

// Client names and versions lose control characters and quotes and are cut to 64 characters.
func TestConnectionLogCleansClientInfo(t *testing.T) {
	base, l := logHTTP(t)
	info, _ := json.Marshal(map[string]string{"name": "evil\"\n" + strings.Repeat("x", 100), "version": "1\r\x1b[31m'`"})
	rpc(t, base, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":`+string(info)+`}}`, nil)
	got := l.text()
	want := "request 1: initialize protocol=2025-06-18\nrequest 1: client=\"evil" + strings.Repeat("x", 60) + "\" version=\"1[31m\""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"":                      "",
		"日本語のクライアント":            "日本語のクライアント",
		"a\tb\u0085c":           "abc",
		strings.Repeat("あ", 70): strings.Repeat("あ", 64),
		"\"q\"\u2028line\u2029": "qline",
		"a\u202eb\u2066c\ufeff": "abc",
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}
