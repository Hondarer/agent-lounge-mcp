package server

import (
	"context"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// idleServer creates a server whose joins end after idle without calls, with a store clock
// that the test moves, and joins clients under the given names.
func idleServer(t *testing.T, idle time.Duration, names ...string) (*Server, *testClock, []*mcp.ClientSession) {
	t.Helper()
	cfg := config.Default()
	cfg.ConnectionIdle = idle
	cfg.InboxWaitMax = 10 * time.Second
	s, sess := newServerWith(t, cfg)
	clock := &testClock{now: time.UnixMilli(1_800_000_000_000).UTC()}
	sess.Store.SetClock(clock.Now)
	var cs []*mcp.ClientSession
	for _, name := range names {
		c := testutil.Connect(t, s.MCP, nil)
		testutil.Call[joined](t, c, "watercooler_join", map[string]any{"name": name})
		cs = append(cs, c)
	}
	return s, clock, cs
}

// connectedOf returns whether watercooler_who of cs shows the session name as connected.
func connectedOf(t *testing.T, cs *mcp.ClientSession, name string) bool {
	t.Helper()
	for _, s := range testutil.Call[who](t, cs, "watercooler_who", nil).Sessions {
		if s.Name == name {
			return s.Connected
		}
	}
	t.Fatalf("%s is not listed", name)
	return false
}

// A join ends after the idle time without calls with its key: the key becomes unknown, other
// sessions see the session as not connected, and its messages wait in the session for the
// agent to join again with the same name.
func TestIdleEndsJoin(t *testing.T) {
	_, clock, cs := idleServer(t, time.Hour, "idle", "bob")
	idle, bob := cs[0], cs[1]
	testutil.Call[sent](t, bob, "chat_send", map[string]any{"to": "idle", "body": "while away"})
	clock.Add(59 * time.Minute)
	if !connectedOf(t, bob, "idle") {
		t.Error("idle is not connected before the idle time")
	}
	clock.Add(time.Minute)
	if connectedOf(t, bob, "idle") { // bob's calls keep bob's join
		t.Error("idle is still connected after the idle time")
	}
	if _, reason := callFails(t, idle, "chat_inbox", nil); reason != tools.ReasonKeyUnknown {
		t.Errorf("call after the idle time: reason %q", reason)
	}
	j := testutil.Call[joined](t, idle, "watercooler_join", map[string]any{"name": "idle"})
	if !j.Resumed || unreadOf(t, j.Unread) != 1 {
		t.Errorf("joined again: %+v", j)
	}
}

// Each call with the key starts the idle time again.
func TestCallsKeepJoin(t *testing.T) {
	_, clock, cs := idleServer(t, time.Hour, "alice")
	for range 3 {
		clock.Add(50 * time.Minute)
		testutil.Call[inbox](t, cs[0], "chat_inbox", nil)
	}
}

// A call in progress, such as a waiting chat_inbox, stops the idle time; it starts again when
// the call ends.
func TestIdleNotCountedDuringCall(t *testing.T) {
	s, clock, cs := idleServer(t, time.Hour, "waiter", "bob")
	waiter, bob := cs[0], cs[1]
	ch := callAsync(context.Background(), waiter, "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	clock.Add(2 * time.Hour)
	testutil.Call[joined](t, bob, "watercooler_join", map[string]any{"name": "bob"}) // bob's own join ended
	if !connectedOf(t, bob, "waiter") {
		t.Error("a session with a waiting call is not connected")
	}
	if !s.d.Joined() {
		t.Error("no live join while a call waits")
	}
	testutil.Call[sent](t, bob, "chat_send", map[string]any{"to": "waiter", "body": "wake up"})
	if out := decode[waitInbox](t, receive(t, ch)); len(out.Messages) != 1 {
		t.Fatalf("waiting call: %+v", out)
	}
	// The time counts from the end of the call.
	clock.Add(59 * time.Minute)
	testutil.Call[inbox](t, waiter, "chat_inbox", nil)
	clock.Add(time.Hour)
	if _, reason := callFails(t, waiter, "chat_inbox", nil); reason != tools.ReasonKeyUnknown {
		t.Errorf("after the idle time: reason %q", reason)
	}
}

// With --connection-idle 0, joins do not end with time.
func TestIdleZeroKeepsJoin(t *testing.T) {
	s, clock, cs := idleServer(t, 0, "stays", "bob")
	clock.Add(1000 * time.Hour)
	testutil.Call[inbox](t, cs[0], "chat_inbox", nil)
	if !connectedOf(t, cs[1], "stays") || !s.d.Joined() {
		t.Error("the join ended with --connection-idle 0")
	}
}
