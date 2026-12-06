package watercoolercli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/connection"
	"github.com/hondarer/agents-watercooler-mcp/internal/server"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/watercoolercli"
)

const token = "alm_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func setup(t *testing.T) server.Session {
	t.Helper()
	dir, err := os.MkdirTemp("", "al-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv(connection.EnvDir, dir)
	t.Setenv(connection.EnvName, "")
	t.Setenv("AGENTS_WATERCOOLER_AS", "")
	t.Setenv("WSL_DISTRO_NAME", "")
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "watercooler.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	local, err := st.EnsureLocalUser(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(t.Context(), "tester", auth.Hash(token), time.Time{}); err != nil {
		t.Fatal(err)
	}
	return server.Session{Store: st, LocalUser: local}
}

// watercooler is an in-process watercooler server whose handler can be replaced (a restart) and whose
// tool calls are recorded.
type watercooler struct {
	*httptest.Server
	sess    server.Session
	handler atomic.Pointer[http.Handler]
	// intercept, when set, may answer a tools/call itself; it returns true when it did.
	intercept atomic.Pointer[func(w http.ResponseWriter, r *http.Request, tool string) bool]
	mu        sync.Mutex
	calls     []call
}

type call struct {
	tool string
	args map[string]any
}

func newWatercooler(t *testing.T, sess server.Session, cfg config.Config) *watercooler {
	t.Helper()
	l := &watercooler{sess: sess}
	l.restart(cfg)
	l.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(b))
			var m struct {
				Method string
				Params struct {
					Name      string
					Arguments map[string]any
				}
			}
			if json.Unmarshal(b, &m) == nil && m.Method == "tools/call" {
				l.mu.Lock()
				l.calls = append(l.calls, call{m.Params.Name, m.Params.Arguments})
				l.mu.Unlock()
				if f := l.intercept.Load(); f != nil && (*f)(w, r, m.Params.Name) {
					return
				}
			}
		}
		(*l.handler.Load()).ServeHTTP(w, r)
	}))
	t.Cleanup(l.Close)
	return l
}

// restart replaces the server by a new one on the same database: every session key becomes
// unknown.
func (l *watercooler) restart(cfg config.Config) {
	h := server.Handler(server.New(cfg, l.sess), l.sess)
	l.handler.Store(&h)
}

func (l *watercooler) endpoint() string { return l.URL + server.MCPPath }

// count returns the number of recorded calls of tool.
func (l *watercooler) count(tool string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, c := range l.calls {
		if c.tool == tool {
			n++
		}
	}
	return n
}

// last returns the arguments of the last recorded call of tool.
func (l *watercooler) last(tool string) map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.calls) - 1; i >= 0; i-- {
		if l.calls[i].tool == tool {
			return l.calls[i].args
		}
	}
	return nil
}

func (l *watercooler) waiting(t *testing.T, n int) bool {
	t.Helper()
	resp, err := http.Get(l.URL + server.HealthPath)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var status struct{ Waiting int }
	return json.NewDecoder(resp.Body).Decode(&status) == nil && status.Waiting == n
}

type result struct {
	code     int
	out, err string
}

func runIn(ctx context.Context, input string, args ...string) result {
	var out, stderr bytes.Buffer
	code := watercoolercli.Run(ctx, args[0], args[1:], strings.NewReader(input), &out, &stderr)
	return result{code, out.String(), stderr.String()}
}

func run(ctx context.Context, args ...string) result { return runIn(ctx, "", args...) }

// secrets returns the token and every session key saved in the connection folder.
func secrets(t *testing.T) []string {
	t.Helper()
	out := []string{token}
	files, _ := filepath.Glob(filepath.Join(os.Getenv(connection.EnvDir), "registrations", "*", "p-*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var p struct {
			Key string `json:"session_key"`
		}
		if json.Unmarshal(b, &p) == nil && p.Key != "" {
			out = append(out, p.Key)
		}
	}
	return out
}

// check asserts the exit code and a fragment of the output, and that the output holds neither
// the token nor a session key.
func check(t *testing.T, r result, code int, fragment string) {
	t.Helper()
	if r.code != code || !strings.Contains(r.out+r.err, fragment) {
		t.Fatalf("want code %d and %q, got %+v", code, fragment, r)
	}
	for _, s := range secrets(t) {
		if strings.Contains(r.out+r.err, s) {
			t.Fatalf("output leaks a secret: %+v", r)
		}
	}
	if strings.Contains(r.out+r.err, `"session_key":`) {
		t.Fatalf("output shows a session_key field: %+v", r)
	}
}

func addConnection(t *testing.T, endpoint string) {
	t.Helper()
	check(t, run(t.Context(), "connection", "add", "--url", endpoint), 0, endpoint)
}

// participant reads the saved file of the participant as of the default registration.
func participant(t *testing.T, as string) *connection.Participant {
	t.Helper()
	reg, err := connection.Load("default")
	if err != nil {
		t.Fatal(err)
	}
	p, err := reg.Participant(as)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConnectionCommands(t *testing.T) {
	sess := setup(t)
	cfg := config.Default()
	cfg.RequireToken = true
	l := newWatercooler(t, sess, cfg)
	ctx := t.Context()
	dir := os.Getenv(connection.EnvDir)
	// Files of the background process of earlier versions are no registrations.
	for _, old := range []string{"default.sock", "default.json", "default.log", "default.lock", "x.registration.json"} {
		if err := os.WriteFile(filepath.Join(dir, old), []byte(`{"name":"default","url":"http://old"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}

	check(t, run(ctx, "call", "watercooler_help"), 3, "connection add")
	check(t, run(ctx, "tools"), 3, "connection add")
	check(t, run(ctx, "connection", "status"), 1, "not registered")
	if r := run(ctx, "connection", "list"); r.code != 0 || r.out != "" {
		t.Fatalf("list without registrations = %+v", r)
	}
	check(t, run(ctx, "connection", "start", "--url", l.endpoint()), 2, "connection add")
	check(t, run(ctx, "connection", "stop"), 2, "connection remove")
	check(t, run(ctx, "connection", "add", "--url", l.endpoint(), "--detach"), 2, "flag provided but not defined")
	check(t, run(ctx, "connection", "add", "--name", "bad/name", "--url", l.endpoint()), 2, "invalid connection name")
	check(t, run(ctx, "connection", "add", "--url", "ftp://x"), 2, "--url")

	// The probe: a wrong token, no token, and no server leave nothing behind.
	check(t, runIn(ctx, "wrong\n", "connection", "add", "--url", l.endpoint(), "--token-stdin"), 1, "refused the token")
	check(t, run(ctx, "connection", "add", "--url", l.endpoint()), 1, "refused the token")
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL + server.MCPPath
	dead.Close()
	check(t, run(ctx, "connection", "add", "--url", deadURL), 1, "nothing was saved")
	check(t, run(ctx, "connection", "status"), 1, "not registered")

	r := runIn(ctx, token+"\nignored\n", "connection", "add", "--url", l.endpoint(), "--token-stdin")
	check(t, r, 0, `"has_token":true`)
	var added map[string]any
	if err := json.Unmarshal([]byte(r.out), &added); err != nil || added["name"] != "default" || added["url"] != l.endpoint() {
		t.Fatalf("add printed %q", r.out)
	}
	check(t, runIn(ctx, token+"\n", "connection", "add", "--url", l.endpoint(), "--token-stdin"), 1, "already registered")
	check(t, runIn(ctx, token+"\n", "connection", "add", "--name", "second", "--url", l.endpoint(), "--token-stdin"), 0, `"name":"second"`)
	check(t, run(ctx, "connection", "status"), 0, `"participants":{}`)
	check(t, run(ctx, "call", "--as", "alice", "--no-profile", "watercooler_join"), 0, `"name":"alice"`)
	check(t, run(ctx, "connection", "status"), 0, `"alice":{"has_session_key":true,"last_join":"alice"}`)
	list := run(ctx, "connection", "list")
	check(t, list, 0, `"name":"second"`)
	if lines := strings.Split(strings.TrimSpace(list.out), "\n"); len(lines) != 2 || !strings.Contains(lines[0], `"name":"default"`) {
		t.Fatalf("list = %q, want the two registrations, one per line", list.out)
	}
	t.Setenv(connection.EnvName, "second")
	check(t, run(ctx, "connection", "status"), 0, `"name":"second"`)
	check(t, run(ctx, "call", "--connection", "default", "--as", "alice", "watercooler_who"), 0, `"you":true`)
	t.Setenv(connection.EnvName, "")

	check(t, run(ctx, "connection", "remove"), 0, "")
	check(t, run(ctx, "connection", "remove"), 1, "not registered")
	check(t, run(ctx, "call", "--as", "alice", "watercooler_who"), 3, "connection add")
	check(t, run(ctx, "connection", "remove", "--name", "second"), 0, "")
	for _, old := range []string{"default.sock", "default.json", "default.log", "default.lock"} {
		if _, err := os.Stat(filepath.Join(dir, old)); err != nil {
			t.Errorf("file of an earlier version %s: %v", old, err)
		}
	}
}

func TestShellCalls(t *testing.T) {
	sess := setup(t)
	l := newWatercooler(t, sess, config.Default())
	addConnection(t, l.endpoint())
	ctx := t.Context()

	check(t, run(ctx, "call", "watercooler_join"), 2, "AGENTS_WATERCOOLER_AS")
	tools := run(ctx, "tools")
	check(t, tools, 0, "Run one agents-watercooler-mcp command per shell call")
	if strings.Contains(tools.out, "background process") {
		t.Errorf("tools still describes a background process")
	}
	for _, tool := range []string{"chat_inbox", "watercooler_join"} {
		schema := run(ctx, "tools", "--schema", tool)
		check(t, schema, 0, "inputSchema")
		var s struct {
			InputSchema struct {
				Properties map[string]any
				Required   []string
			}
		}
		if err := json.Unmarshal([]byte(schema.out), &s); err != nil || len(s.InputSchema.Properties) == 0 {
			t.Fatalf("tools --schema %s = %q", tool, schema.out)
		}
		if _, ok := s.InputSchema.Properties["session_key"]; ok {
			t.Errorf("tools --schema %s shows session_key", tool)
		}
	}
	// watercooler_help and watercooler_info need no participant.
	if help := run(ctx, "call", "watercooler_help"); help.code != 0 || !strings.HasPrefix(help.out, "# ") {
		t.Errorf("watercooler_help = %+v, want the text of the guide", help)
	}
	check(t, run(ctx, "call", "watercooler_info"), 0, `{"`)
	check(t, run(ctx, "call", "--as", "alice", "unknown"), 2, "unknown tool")
	check(t, run(ctx, "call", "--as", "alice", "chat_inbox", "wait_seconds=no"), 2, "usable keys")
	check(t, run(ctx, "call", "--as", "alice", "chat_inbox", "session_key=x"), 2, "do not pass session_key")
	check(t, runIn(ctx, `{"session_key":"x"}`, "call", "--as", "alice", "--json", "-", "chat_inbox"), 2, "do not pass session_key")
	// Never joined: the server's error, without joining.
	check(t, run(ctx, "call", "--as", "nobody", "chat_inbox"), 1, "session_key is missing")
	if n := l.count("watercooler_join"); n != 0 {
		t.Fatalf("joins = %d, want 0", n)
	}

	check(t, run(ctx, "call", "--as", "Ａlice", "--no-profile", "watercooler_join", "agent=first"), 0, `"name":"Alice"`)
	saved := participant(t, "Alice")
	var savedJoin map[string]any
	if err := json.Unmarshal(saved.Join, &savedJoin); err != nil || saved.Key == "" || saved.Name != "Alice" ||
		savedJoin["agent"] != "first" || savedJoin["name"] != "Alice" || savedJoin["session_key"] != nil {
		t.Fatalf("saved participant = %+v", saved)
	}
	if _, given := l.last("watercooler_join")["session_key"]; given {
		t.Error("the first join passed a session_key")
	}
	// Joining again passes the saved key: the server updates the profile, and the key changes.
	check(t, run(ctx, "call", "--as", "Alice", "--no-profile", "watercooler_join", "agent=second"), 0, `"agent":"second"`)
	if got := l.last("watercooler_join")["session_key"]; got != saved.Key {
		t.Errorf("the second join passed session_key %v, want the saved key", got)
	}
	if again := participant(t, "Alice"); again.Key == saved.Key || again.Key == "" {
		t.Error("the key did not change after joining again")
	}
	t.Setenv("AGENTS_WATERCOOLER_AS", "bob")
	check(t, run(ctx, "call", "--no-profile", "watercooler_join", "name=Robert"), 0, `"name":"Robert"`)
	check(t, run(ctx, "connection", "status"), 0, `"bob":{"has_session_key":true,"last_join":"Robert"}`)
	// Options are accepted after the tool name too, and the output is the structured result
	// of the tool alone (one line), with the key attached by the CLI.
	after := run(ctx, "call", "watercooler_who", "--as", "Alice")
	check(t, after, 0, `"you":true`)
	if got := l.last("watercooler_who")["session_key"]; got != participant(t, "Alice").Key {
		t.Errorf("watercooler_who passed session_key %v, want the saved key", got)
	}
	if strings.Contains(after.out, `"structuredContent"`) || strings.Contains(after.out, `"content"`) || strings.Count(after.out, "\n") != 1 {
		t.Errorf("call printed %q, want the structured result on one line", after.out)
	}

	// An interrupted call closes its HTTP request: the server stops waiting, and the key stays.
	joins := l.count("watercooler_join")
	waitCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan result, 1)
	go func() { done <- run(waitCtx, "call", "--as", "Alice", "chat_inbox", "wait_seconds=15") }()
	testutil.WaitFor(t, func() bool { return l.waiting(t, 1) }, "inbox never started")
	check(t, run(ctx, "call", "--as", "Alice", "chat_send", "to=Robert", "body=concurrent"), 0, "message_id")
	check(t, run(ctx, "call", "chat_inbox"), 0, "concurrent")
	cancel()
	check(t, <-done, 130, "")
	testutil.WaitFor(t, func() bool { return l.waiting(t, 0) }, "inbox was not canceled")
	check(t, run(ctx, "call", "--as", "Alice", "watercooler_who"), 0, "Alice")
	if n := l.count("watercooler_join"); n != joins {
		t.Fatalf("joins after the interruption = %d, want %d", n, joins)
	}

	// Taken over and deleted: the server's error, without joining again.
	other := testutil.ConnectHTTP(t, l.endpoint())
	testutil.Call[map[string]any](t, other, "watercooler_join", map[string]any{"name": "Alice"})
	joins = l.count("watercooler_join")
	check(t, run(ctx, "call", "--as", "Alice", "chat_inbox"), 1, "took the session over")
	check(t, run(ctx, "call", "--as", "Alice", "chat_inbox"), 1, "took the session over")
	if n := l.count("watercooler_join"); n != joins {
		t.Fatalf("joins after taken_over = %d, want %d", n, joins)
	}
	if _, err := sess.Store.RemoveSession(ctx, store.LocalUser, "Robert"); err != nil {
		t.Fatal(err)
	}
	check(t, run(ctx, "call", "chat_inbox"), 1, "was deleted")
	if n := l.count("watercooler_join"); n != joins {
		t.Fatalf("joins after session_deleted = %d, want %d", n, joins)
	}
}

func TestJoinAgain(t *testing.T) {
	sess := setup(t)
	cfg := config.Default()
	cfg.ConnectionIdle = time.Second
	l := newWatercooler(t, sess, cfg)
	addConnection(t, l.endpoint())
	ctx := t.Context()
	call := func(args ...string) result { return run(ctx, append([]string{"call", "--as", "alice"}, args...)...) }
	check(t, call("--no-profile", "watercooler_join", "name=Alice", "agent=prior-profile"), 0, "prior-profile")
	sends := func() (int, int) { return l.count("watercooler_join"), l.count("watercooler_who") }

	// The join ends after the idle time: one join with the saved values, one resend.
	first := participant(t, "alice").Key
	time.Sleep(1300 * time.Millisecond)
	j, w := sends()
	check(t, call("watercooler_who"), 0, "prior-profile")
	if j2, w2 := sends(); j2 != j+1 || w2 != w+2 {
		t.Fatalf("after the idle end: joins +%d, watercooler_who +%d; want +1 and +2", j2-j, w2-w)
	}
	if joined := l.last("watercooler_join"); joined["agent"] != "prior-profile" || joined["name"] != "Alice" {
		t.Fatalf("joined again with %v", joined)
	}
	if key := participant(t, "alice").Key; key == first || key == "" {
		t.Fatal("the new key was not saved")
	}

	// A restart of the server: the same.
	cfg.ConnectionIdle = 0
	l.restart(cfg)
	j, w = sends()
	check(t, call("watercooler_who"), 0, "prior-profile")
	if j2, w2 := sends(); j2 != j+1 || w2 != w+2 {
		t.Fatalf("after a restart: joins +%d, watercooler_who +%d; want +1 and +2", j2-j, w2-w)
	}

	// Concurrent calls that all find the key unknown join again once.
	l.restart(cfg)
	j, w = sends()
	done := make(chan result, 4)
	for range 4 {
		go func() { done <- call("watercooler_who") }()
	}
	for range 4 {
		check(t, <-done, 0, "prior-profile")
	}
	if j2, w2 := sends(); j2 != j+1 || w2 > w+8 {
		t.Fatalf("concurrent calls after a restart: joins +%d, watercooler_who +%d; want +1 and at most +8", j2-j, w2-w)
	}

	// A call that still fails after joining again is not sent a third time.
	l.restart(cfg)
	stale := func(w http.ResponseWriter, r *http.Request, tool string) bool {
		if tool != "watercooler_who" {
			return false
		}
		l.restart(cfg) // every watercooler_who finds its key unknown
		return false
	}
	l.intercept.Store(&stale)
	j, w = sends()
	check(t, call("watercooler_who"), 1, "session_key is not valid")
	if j2, w2 := sends(); j2 != j+1 || w2 != w+2 {
		t.Fatalf("a call failing twice: joins +%d, watercooler_who +%d; want +1 and +2", j2-j, w2-w)
	}
	l.intercept.Store(nil)
}

func TestUnknownOutcome(t *testing.T) {
	sess := setup(t)
	l := newWatercooler(t, sess, config.Default())
	addConnection(t, l.endpoint())
	ctx := t.Context()
	check(t, run(ctx, "call", "--as", "alice", "--no-profile", "watercooler_join"), 0, "alice")
	check(t, run(ctx, "call", "--as", "bob", "--no-profile", "watercooler_join"), 0, "bob")
	var sse atomic.Bool
	var deliveries atomic.Int32
	drop := func(w http.ResponseWriter, r *http.Request, tool string) bool {
		if tool != "chat_send" {
			return false
		}
		// Run the call, then break the connection in the middle of the response.
		(*l.handler.Load()).ServeHTTP(httptest.NewRecorder(), r)
		deliveries.Add(1)
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err == nil {
			kind, partial := "application/json", "{"
			if sse.Load() {
				kind, partial = "text/event-stream", "event: message\ndata: {"
			}
			_, _ = rw.WriteString("HTTP/1.1 200 OK\r\nContent-Type: " + kind + "\r\nContent-Length: 10000\r\n\r\n" + partial)
			_ = rw.Flush()
			_ = conn.Close()
		}
		return true
	}
	l.intercept.Store(&drop)
	check(t, run(ctx, "call", "--as", "alice", "chat_send", "to=bob", "body=once"), 3, "outcome is unknown")
	if n := deliveries.Load(); n != 1 {
		t.Fatalf("send attempts = %d, want 1", n)
	}
	sse.Store(true)
	check(t, run(ctx, "call", "--as", "alice", "chat_send", "to=bob", "body=broken-sse"), 3, "outcome is unknown")
	if n := deliveries.Load(); n != 2 {
		t.Fatalf("send attempts after SSE loss = %d, want 2", n)
	}
	l.intercept.Store(nil)
	inbox := run(ctx, "call", "--as", "bob", "chat_inbox")
	check(t, inbox, 0, "broken-sse")
	if strings.Count(inbox.out, `"body":"once"`) != 1 {
		t.Fatalf("inbox = %q, want the message once", inbox.out)
	}

	// A server that cannot be reached.
	l.Close()
	check(t, run(ctx, "call", "--as", "alice", "watercooler_who"), 3, "cannot reach the MCP server")
}

func TestUnauthorized(t *testing.T) {
	sess := setup(t)
	cfg := config.Default()
	cfg.RequireToken = true
	l := newWatercooler(t, sess, cfg)
	ctx := t.Context()
	check(t, runIn(ctx, token+"\n", "connection", "add", "--url", l.endpoint(), "--token-stdin"), 0, `"has_token":true`)
	check(t, run(ctx, "call", "--as", "one", "--no-profile", "watercooler_join"), 0, `"name":"one"`)
	refuse := func(w http.ResponseWriter, r *http.Request, tool string) bool {
		if tool != "watercooler_who" {
			return false
		}
		http.Error(w, "invalid token "+token, http.StatusUnauthorized)
		return true
	}
	l.intercept.Store(&refuse)
	check(t, run(ctx, "call", "--as", "one", "watercooler_who"), 3, "connection remove")
	l.intercept.Store(nil)
	// A rotated token: every request is refused, also the initialization.
	if err := sess.Store.RotateToken(ctx, "tester", auth.Hash("alm_rotated"), time.Time{}); err != nil {
		t.Fatal(err)
	}
	check(t, run(ctx, "call", "--as", "one", "watercooler_who"), 3, "HTTP 401")
	check(t, run(ctx, "tools"), 3, "connection add again")
}

func TestFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows protects the folder with an owner-only DACL instead of modes")
	}
	sess := setup(t)
	l := newWatercooler(t, sess, config.Default())
	addConnection(t, l.endpoint())
	check(t, run(t.Context(), "call", "--as", "alice", "--no-profile", "watercooler_join"), 0, "alice")
	root := filepath.Join(os.Getenv(connection.EnvDir), "registrations")
	files, _ := filepath.Glob(filepath.Join(root, "default", "*"))
	if len(files) != 3 { // registration.json, p-<hex>.json, p-<hex>.lock
		t.Fatalf("files = %v", files)
	}
	for _, f := range files {
		fi, err := os.Stat(f)
		if err != nil || fi.Mode().Perm() != 0600 {
			t.Errorf("%s: mode %v, err %v; want 0600", f, fi.Mode().Perm(), err)
		}
	}
	for _, d := range []string{root, filepath.Join(root, "default")} {
		fi, err := os.Stat(d)
		if err != nil || fi.Mode().Perm() != 0700 {
			t.Errorf("%s: mode %v, err %v; want 0700", d, fi.Mode().Perm(), err)
		}
	}
	// A folder other users can reach is refused.
	if err := os.Chmod(root, 0755); err != nil {
		t.Fatal(err)
	}
	check(t, run(t.Context(), "call", "watercooler_help"), 3, "accessible to other users")
}

// TestBinary runs the built command as agents do: separate processes, one per call, with the
// token from standard input, and a call killed while it waits.
func TestBinary(t *testing.T) {
	sess := setup(t)
	cfg := config.Default()
	cfg.RequireToken = true
	l := newWatercooler(t, sess, cfg)

	bin := filepath.Join(t.TempDir(), "agents-watercooler-mcp")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../cmd/agents-watercooler-mcp")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	command := func(input string, args ...string) result {
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Stdin = strings.NewReader(input)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		b, err := cmd.Output()
		code := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return result{code, string(b), stderr.String()}
	}
	endpoint := l.endpoint()
	check(t, command("wrong\n", "connection", "add", "--url", endpoint, "--token-stdin"), 1, "refused the token")
	check(t, command(token+"\nignored\n", "connection", "add", "--url", endpoint, "--token-stdin"), 0, endpoint)
	check(t, command(`{"name":123}`, "call", "--as", "one", "--json", "-", "--no-profile", "watercooler_join"), 2, "usable keys")
	check(t, command(`{"agent":"ignored"}`, "call", "--as", "one", "--json", "-", "--no-profile", "watercooler_join", "agent=@@literal"), 0, `"agent":"@literal"`)
	check(t, command("", "call", "--as", "one", "watercooler_who"), 0, `"name":"one"`)
	check(t, command("", "connection", "status"), 0, `"last_join":"one"`)
	joins := l.count("watercooler_join")
	killed := exec.CommandContext(t.Context(), bin, "call", "--as", "one", "chat_inbox", "wait_seconds=20")
	if err := killed.Start(); err != nil {
		t.Fatal(err)
	}
	defer killed.Process.Kill()
	testutil.WaitFor(t, func() bool { return l.waiting(t, 1) }, "binary inbox never started")
	if err := killed.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = killed.Wait()
	testutil.WaitFor(t, func() bool { return l.waiting(t, 0) }, "killed call was not canceled")
	check(t, command("", "call", "--as", "one", "watercooler_who"), 0, `"you":true`)
	if n := l.count("watercooler_join"); n != joins {
		t.Fatalf("joins after the kill = %d, want %d", n, joins)
	}
	check(t, command("", "connection", "remove"), 0, "")
}

func TestJoinProfileFromCallDirectory(t *testing.T) {
	sess := setup(t)
	l := newWatercooler(t, sess, config.Default())
	addConnection(t, l.endpoint())
	root := t.TempDir()
	t.Chdir(root)
	for _, args := range [][]string{
		{"init", "-b", "test-branch"},
		{"remote", "add", "origin", "https://user:secret@example.com/Team/Repo.git"},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	ctx := t.Context()
	check(t, run(ctx, "call", "--as", "profile", "watercooler_join", "machine=explicit-host"), 0, "example.com/team/repo")
	args := l.last("watercooler_join")
	if args["machine"] != "explicit-host" || args["origin"] != "https://example.com/Team/Repo.git" ||
		args["branch"] != "test-branch" || strings.Contains(strings.TrimSpace(args["folder"].(string)), "nested") {
		t.Fatalf("profile sent = %#v", args)
	}
	var saved map[string]any
	if err := json.Unmarshal(participant(t, "profile").Join, &saved); err != nil {
		t.Fatal(err)
	}
	for key, value := range saved {
		text, ok := value.(string)
		if !ok {
			continue
		}
		if strings.Contains(text, "\n") || strings.Contains(text, "\r") {
			t.Fatalf("saved join %s = %q, want no newline", key, text)
		}
	}
	check(t, run(ctx, "call", "--as", "profile", "--no-profile", "watercooler_join", "agent=explicit-agent"), 0, "explicit-agent")
	if args := l.last("watercooler_join"); len(args) != 3 || args["name"] != "profile" || args["agent"] != "explicit-agent" || args["session_key"] == nil {
		t.Fatalf("profile with --no-profile = %#v", args)
	}
}
