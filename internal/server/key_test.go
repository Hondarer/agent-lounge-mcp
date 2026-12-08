package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// keyToolArgs are valid arguments, apart from session_key, of the tools that take one.
var keyToolArgs = map[string]map[string]any{
	"chat_send":     {"to": "x", "body": "hi"},
	"chat_ack":      {"message_ids": []int64{1}},
	"chat_status":   {"message_id": 1},
	"chat_room":     {"action": "list"},
	"memory_put":    {"body": "b"},
	"memory_get":    {"id": 1},
	"memory_pin":    {"id": 1},
	"memory_forget": {"id": 1},
}

// callFails calls a tool, checks that it fails, and returns the error text and the reason code
// of its _meta ("" when none).
func callFails(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatalf("%s %v should fail", name, args)
	}
	reason, _ := res.Meta[tools.ReasonMetaKey].(string)
	return testutil.Text(res), reason
}

// withKey returns args with session_key set to key.
func withKey(args map[string]any, key string) map[string]any {
	out := map[string]any{"session_key": key}
	for k, v := range args {
		out[k] = v
	}
	return out
}

// watercooler_join returns a key of at least 128 bits, a new one on every call; the tools that act
// as a session take it as an optional argument, and watercooler_help and watercooler_info take none.
func TestSessionKeyIssuedAndInSchemas(t *testing.T) {
	s, _ := newServer(t)
	cs := testutil.Connect(t, s.MCP, nil)
	a := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "alice"})
	b := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "alice"})
	if len(a.SessionKey) < 22 || a.SessionKey == b.SessionKey {
		t.Errorf("keys %q and %q", a.SessionKey, b.SessionKey)
	}

	list, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		schema, _ := tool.InputSchema.(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		prop, has := props["session_key"].(map[string]any)
		required, _ := schema["required"].([]any)
		for _, r := range required {
			if r == "session_key" {
				t.Errorf("%s requires session_key", tool.Name)
			}
		}
		switch tool.Name {
		case "watercooler_help", "watercooler_info",
			"admin_user_list", "admin_user_expiry", "admin_user_remove", "admin_user_allow_from":
			if has {
				t.Errorf("%s takes session_key", tool.Name)
			}
		default:
			desc, _ := prop["description"].(string)
			if !has || !strings.Contains(desc, "watercooler_join") || !strings.Contains(desc, "every call") {
				t.Errorf("%s: session_key property %v", tool.Name, prop)
			}
		}
		if tool.Name == "watercooler_join" && !strings.Contains(tool.Description, "session_key") {
			t.Errorf("watercooler_join description does not mention session_key")
		}
	}
	if in := cs.InitializeResult().Instructions; !strings.Contains(in, "session_key") {
		t.Errorf("instructions do not mention session_key: %s", in)
	}
}

// A wrong key, and a key from before a restart of the server, are unknown keys.
func TestUnknownKey(t *testing.T) {
	s, sess := newServer(t)
	cs := testutil.Connect(t, s.MCP, nil)
	key := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "alice"}).SessionKey
	msg, reason := callFails(t, cs, "watercooler_who", map[string]any{"session_key": "wrong"})
	if reason != tools.ReasonKeyUnknown || !strings.Contains(msg, "watercooler_join") {
		t.Errorf("wrong key: %s (reason %q)", msg, reason)
	}

	// A restarted server (another Server on the same database) knows no key; joining again with
	// the same name continues the session.
	restarted := New(s.cfg, sess)
	cs2 := testutil.Connect(t, restarted.MCP, nil)
	if _, reason := callFails(t, cs2, "chat_inbox", map[string]any{"session_key": key}); reason != tools.ReasonKeyUnknown {
		t.Errorf("key after restart: reason %q", reason)
	}
	if j := testutil.Call[joined](t, cs2, "watercooler_join", map[string]any{"name": "alice"}); !j.Resumed {
		t.Errorf("join after restart: %+v", j)
	}
}

// A key is bound to the user that got it: passed in a request of another user, it is unknown.
func TestOtherUsersKeyIsUnknown(t *testing.T) {
	base, sess := tokenServer(t, config.Default())
	alice, bob := newUser(t, sess, "alice"), newUser(t, sess, "bob")
	a, err := testutil.ConnectToken(t, base+MCPPath, alice)
	if err != nil {
		t.Fatal(err)
	}
	key := testutil.Call[joined](t, a, "watercooler_join", map[string]any{"name": "a"}).SessionKey
	b, err := testutil.ConnectToken(t, base+MCPPath, bob)
	if err != nil {
		t.Fatal(err)
	}
	local := testutil.ConnectHTTP(t, base+MCPPath)
	for name, cs := range map[string]*mcp.ClientSession{"bob": b, "no token": local} {
		if _, reason := callFails(t, cs, "chat_inbox", map[string]any{"session_key": key}); reason != tools.ReasonKeyUnknown {
			t.Errorf("%s with alice's key: reason %q", name, reason)
		}
		// Nor does watercooler_join with it end alice's join.
		testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "other", "session_key": key})
	}
	// The key still works for alice.
	testutil.Call[who](t, a, "watercooler_who", nil)
}

// watercooler_join with the caller's own key and the same name updates the profile: it returns a
// new key, and the old one becomes unknown (not taken over).
func TestJoinWithOwnKeyUpdatesProfile(t *testing.T) {
	s, cs := waitServer(t, 10*time.Second, "alice")
	old := testutil.Call[joined](t, cs[0], "watercooler_join", map[string]any{"name": "alice"}).SessionKey
	ch := callAsync(context.Background(), cs[0], "chat_inbox", map[string]any{"wait_seconds": 10, "session_key": old})
	waitingCalls(t, s, 1)
	j := testutil.Call[joined](t, cs[0], "watercooler_join", map[string]any{"name": "alice", "agent": "new-agent", "session_key": old})
	if j.SessionKey == old || !j.Resumed || j.Agent != "new-agent" {
		t.Fatalf("update = %+v", j)
	}
	// The call waiting with the old key returns no messages.
	if out := decode[waitInbox](t, receive(t, ch)); len(out.Messages) != 0 {
		t.Errorf("waiting call after the update: %+v", out)
	}
	if _, reason := callFails(t, cs[0], "watercooler_who", map[string]any{"session_key": old}); reason != tools.ReasonKeyUnknown {
		t.Errorf("old key after the update: reason %q", reason)
	}
	testutil.Call[who](t, cs[0], "watercooler_who", map[string]any{"session_key": j.SessionKey})
}

// Switching to another name wakes a chat_inbox waiting with the old key: it returns empty
// messages, and the messages of the old session stay unread there.
func TestSwitchEndsWaitingInbox(t *testing.T) {
	s, cs := waitServer(t, 10*time.Second, "alice", "bob")
	alice, bob := cs[0], cs[1]
	old := testutil.Call[joined](t, bob, "watercooler_join", map[string]any{"name": "bob"}).SessionKey
	ch := callAsync(context.Background(), bob, "chat_inbox", map[string]any{"wait_seconds": 10, "session_key": old})
	waitingCalls(t, s, 1)
	testutil.Call[joined](t, bob, "watercooler_join", map[string]any{"name": "bob-2", "session_key": old})
	if out := decode[waitInbox](t, receive(t, ch)); len(out.Messages) != 0 {
		t.Errorf("waiting call after the switch: %+v", out)
	}
	waitingCalls(t, s, 0)
	testutil.Call[sent](t, alice, "chat_send", map[string]any{"to": "bob", "body": "to the old name"})
	if j := testutil.Call[joined](t, bob, "watercooler_join", map[string]any{"name": "bob"}); unreadOf(t, j.Unread) != 1 {
		t.Errorf("old session after the switch: %+v", j)
	}
}

// A taken-over key reports the reason on the waiting call and on later calls; the join that
// took over works.
func TestTakeOverReason(t *testing.T) {
	s, cs := waitServer(t, 10*time.Second, "worker")
	ch := callAsync(context.Background(), cs[0], "chat_inbox", map[string]any{"wait_seconds": 10})
	waitingCalls(t, s, 1)
	second := testutil.Connect(t, s.MCP, nil)
	testutil.Call[joined](t, second, "watercooler_join", map[string]any{"name": "worker"})
	res := receive(t, ch)
	if reason, _ := res.Meta[tools.ReasonMetaKey].(string); !res.IsError || reason != tools.ReasonTakenOver {
		t.Errorf("waiting call after takeover: %s (meta %v)", testutil.Text(res), res.Meta)
	}
	if _, reason := callFails(t, cs[0], "watercooler_who", nil); reason != tools.ReasonTakenOver {
		t.Errorf("next call after takeover: reason %q", reason)
	}
	testutil.Call[who](t, second, "watercooler_who", nil)
}

// The unread count comes with watercooler_join and with successful calls with a key, not with
// watercooler_help or watercooler_info, and not with errors.
func TestUnreadOnlyWithKey(t *testing.T) {
	cs := clients(t, "alice", "bob")
	testutil.Call[sent](t, cs[0], "chat_send", map[string]any{"to": "bob", "body": "x"})
	if j := testutil.Call[joined](t, cs[1], "watercooler_join", map[string]any{"name": "bob"}); unreadOf(t, j.Unread) != 1 {
		t.Errorf("join: %+v", j)
	}
	for _, name := range []string{"watercooler_info", "watercooler_help"} {
		res, err := cs[1].CallTool(context.Background(), &mcp.CallToolParams{Name: name})
		if err != nil || res.IsError {
			t.Fatalf("%s: %v %v", name, err, res)
		}
		if strings.Contains(testutil.Text(res), "\nUnread messages:") {
			t.Errorf("%s reports unread messages", name)
		}
	}
	if w := testutil.Call[who](t, cs[1], "watercooler_who", nil); unreadOf(t, w.Unread) != 1 {
		t.Errorf("who: %+v", w)
	}
}

// Every call with a live key advances the session's time of last use, a failed one too, but
// not once the server has begun to stop.
func TestLastUseWithKey(t *testing.T) {
	s, sess := newServer(t)
	clock := &testClock{now: time.UnixMilli(1_800_000_000_000).UTC()}
	sess.Store.SetClock(clock.Now)
	cs := testutil.Connect(t, s.MCP, nil)
	testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "alice"})
	lastSeen := func() time.Time {
		list, _, err := sess.Store.ListSessions(context.Background(), sess.LocalUser.ID, 10)
		if err != nil || len(list) != 1 {
			t.Fatalf("sessions: %+v, %v", list, err)
		}
		return list[0].LastSeenAt
	}
	before := lastSeen()
	clock.Add(time.Minute)
	testutil.CallErr(t, cs, "chat_history", map[string]any{"limit": -1})
	after := lastSeen()
	if !after.After(before) {
		t.Errorf("failed call: last use %s, then %s", before, after)
	}
	// Calls without a key, or with a wrong one, do not count.
	clock.Add(time.Minute)
	callFails(t, cs, "watercooler_who", map[string]any{"session_key": "wrong"})
	testutil.Call[info](t, cs, "watercooler_info", nil)
	if got := lastSeen(); !got.Equal(after) {
		t.Errorf("calls without a valid key moved the last use to %s", got)
	}
	s.BeginShutdown()
	clock.Add(time.Minute)
	callFails(t, cs, "watercooler_who", nil)
	if got := lastSeen(); !got.Equal(after) {
		t.Errorf("a call while stopping moved the last use to %s", got)
	}
}
