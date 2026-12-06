package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
)

// cancelVersions are the protocol versions whose cancellation is checked: the last one before
// 2026-07-28, whose cancellation the SDK's stateless handler does not pass to the tools (the
// server detects the end of the HTTP request itself), and 2026-07-28.
var cancelVersions = []string{"2025-11-25", "2026-07-28"}

// cancelServer serves a server whose chat_inbox waits up to 10 seconds over HTTP.
func cancelServer(t *testing.T) (*Server, string) {
	t.Helper()
	cfg := config.Default()
	cfg.InboxWaitMax = 10 * time.Second
	s, sess := newServerWith(t, cfg)
	hs := httptest.NewServer(Handler(s, sess))
	t.Cleanup(hs.Close)
	return s, hs.URL
}

// stopsWaiting checks that the server stops the waiting call within 3 seconds.
func stopsWaiting(t *testing.T, s *Server) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for s.d.WaitingCalls() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("the server kept waiting for 3 seconds after the call was given up")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// messageStaysUnread sends a message to the session of key after its waiting call was given
// up, and checks that the session receives it with its next call: the given-up call neither
// took it nor changed its state.
func messageStaysUnread(t *testing.T, base, version, key string) {
	t.Helper()
	_, b := rawCall(t, base, version, "watercooler_join", map[string]any{"name": "sender-" + version})
	bobKey, _ := b.StructuredContent["session_key"].(string)
	if _, r := rawCall(t, base, version, "chat_send", map[string]any{"session_key": bobKey, "to": "waiter-" + version, "body": "after the cancel"}); r.IsError {
		t.Fatalf("chat_send: %+v", r)
	}
	_, r := rawCall(t, base, version, "chat_inbox", map[string]any{"session_key": key})
	b2, _ := json.Marshal(r.StructuredContent["messages"])
	if r.IsError || !strings.Contains(string(b2), "after the cancel") {
		t.Errorf("inbox after the cancel: %+v", r)
	}
}

// A waiting chat_inbox stops when the client closes its HTTP request, under each version, and
// the message state does not change.
func TestInboxWaitStopsWhenRequestCloses(t *testing.T) {
	for _, v := range cancelVersions {
		t.Run(v, func(t *testing.T) {
			s, base := cancelServer(t)
			_, j := rawCall(t, base, v, "watercooler_join", map[string]any{"name": "waiter-" + v})
			key, _ := j.StructuredContent["session_key"].(string)

			args, _ := json.Marshal(map[string]any{"session_key": key, "wait_seconds": 10})
			body, h := rawRequest(v, "tools/call", "chat_inbox", `"name":"chat_inbox","arguments":`+string(args))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+MCPPath, strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			for k, val := range h {
				req.Header.Set(k, val)
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				if res, err := http.DefaultClient.Do(req); err == nil {
					// The response headers may come before the result; reading the body waits.
					buf := make([]byte, 1)
					res.Body.Read(buf)
					res.Body.Close()
				}
			}()
			waitingCalls(t, s, 1)
			cancel()
			<-done
			stopsWaiting(t, s)
			messageStaysUnread(t, base, v, key)
		})
	}
}

// A waiting chat_inbox stops when an SDK client cancels the call, under each version, and the
// message state does not change.
func TestInboxWaitStopsWhenClientCancels(t *testing.T) {
	for _, v := range cancelVersions {
		t.Run(v, func(t *testing.T) {
			s, base := cancelServer(t)
			cs := connectVersion(t, base+MCPPath, v)
			key := testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": "waiter-" + v}).SessionKey
			ctx, cancel := context.WithCancel(context.Background())
			ch := callAsync(ctx, cs, "chat_inbox", map[string]any{"wait_seconds": 10})
			waitingCalls(t, s, 1)
			cancel()
			select {
			case r := <-ch:
				if r.err == nil {
					t.Errorf("cancelled call returned %v", testutil.Text(r.res))
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the cancelled call did not return")
			}
			stopsWaiting(t, s)
			messageStaysUnread(t, base, v, key)
		})
	}
}
