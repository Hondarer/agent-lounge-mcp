package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// After the stop begins, every tool fails with the shutdown message, joined or not.
func TestShutdownFailsToolCalls(t *testing.T) {
	s, cs := waitServer(t, 10*time.Second, "alice")
	fresh := testutil.Connect(t, s.MCP, nil)
	s.BeginShutdown()
	args := map[string]map[string]any{
		"watercooler_join":      {"name": "alice"},
		"chat_send":             {"to": "bob", "body": "x"},
		"chat_inbox":            {"wait_seconds": 10},
		"chat_ack":              {"message_ids": []int64{1}},
		"chat_status":           {"message_id": 1},
		"chat_room":             {"action": "list"},
		"memory_get":            {"id": 1},
		"memory_pin":            {"id": 1},
		"memory_forget":         {"id": 1},
		"admin_user_expiry":     {"name": "x", "never": true},
		"admin_user_remove":     {"name": "x"},
		"admin_user_allow_from": {"name": "x", "any": true},
	}
	for _, c := range []*mcp.ClientSession{cs[0], fresh} {
		for _, name := range toolNames {
			if msg := testutil.CallErr(t, c, name, args[name]); msg != tools.ShutdownMessage {
				t.Errorf("%s while stopping: %q", name, msg)
			}
		}
	}
}

func TestShutdownEndsWaitingInbox(t *testing.T) {
	s, cs := waitServer(t, 10*time.Second, "bob")
	ch := callAsync(context.Background(), cs[0], "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	s.BeginShutdown()
	res := receive(t, ch)
	if !res.IsError || testutil.Text(res) != tools.ShutdownMessage {
		t.Errorf("waiting call: %s", testutil.Text(res))
	}
	waitingCalls(t, s, 0)
}

// The server declares no logging capability: the stop reaches agents only as the error of
// their tool calls.
func TestNoLoggingCapability(t *testing.T) {
	s, _ := newServer(t)
	cs := testutil.Connect(t, s.MCP, nil)
	caps := cs.InitializeResult().Capabilities
	if caps.Logging != nil {
		t.Errorf("logging capability declared: %+v", caps.Logging)
	}
	if caps.Tools == nil {
		t.Error("tools capability missing")
	}
}

// /healthz keeps answering while the server stops, with the state "stopping".
func TestHealthWhileStopping(t *testing.T) {
	s, sess := newServer(t)
	hs := httptest.NewServer(Handler(s, sess))
	t.Cleanup(hs.Close)
	s.BeginShutdown()
	res, err := http.Get(hs.URL + HealthPath)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body struct {
		State string `json:"state"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || body.State != "stopping" {
		t.Errorf("status %d, state %q", res.StatusCode, body.State)
	}
}

// WaitForJoins returns at once without live joins; with one it waits until the deadline, or
// until the join ends after the idle time.
func TestWaitForJoins(t *testing.T) {
	cfg := config.Default()
	cfg.ConnectionIdle = time.Hour
	s, sess := newServerWith(t, cfg)
	clock := &testClock{now: time.UnixMilli(1_800_000_000_000).UTC()}
	sess.Store.SetClock(clock.Now)
	start := time.Now()
	s.WaitForJoins(context.Background())
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("without joins it waited %s", elapsed)
	}

	// A connection that has not joined does not count.
	cs := testutil.Connect(t, s.MCP, nil)
	testutil.Call[info](t, cs, "watercooler_info", nil)
	start = time.Now()
	s.WaitForJoins(context.Background())
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("with a connection but no join it waited %s", elapsed)
	}

	testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "alice"})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start = time.Now()
	s.WaitForJoins(ctx)
	if elapsed := time.Since(start); elapsed < 200*time.Millisecond {
		t.Errorf("with a join it returned after %s, before the deadline", elapsed)
	}

	done := make(chan struct{})
	go func() {
		s.WaitForJoins(context.Background())
		close(done)
	}()
	clock.Add(time.Hour)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("WaitForJoins did not return after the join ended")
	}
}
