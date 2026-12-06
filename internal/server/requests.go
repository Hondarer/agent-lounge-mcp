package server

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// requestHeader is the internal header that carries the number of an HTTP request to the
// tools (see requestTracker). It is not part of MCP.
const requestHeader = "X-Agents-Watercooler-Request"

// requestTracker numbers the HTTP requests to MCPPath, counted from 1 since the server
// started, and keeps the context of each request while it is served.
//
// The stateless handler of the Go SDK (v1.9.0) does not tell a tool that the client closed the
// HTTP request under the protocol versions up to 2025-11-25 (it does under 2026-07-28, with
// PropagateRequestCancellation). So the server detects it itself: track passes the number in
// requestHeader, which the SDK hands to the tools with the request headers, and lookup finds
// the request's context by it; a tool call ends when either context ends (see
// tools.Deps.HTTPRequest). The number also names the request in the diagnostics (connLog).
type requestTracker struct {
	next atomic.Int64
	// live holds the context of each request being served, by number.
	live sync.Map
}

func newRequestTracker() *requestTracker {
	return &requestTracker{}
}

// track numbers each request and records its context until it is served. The header is set
// on every request, overwriting one a client sent, so that a client cannot point a tool at
// another request.
func (t *requestTracker) track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := t.next.Add(1)
		t.live.Store(n, r.Context())
		defer t.live.Delete(n)
		r.Header.Set(requestHeader, strconv.FormatInt(n, 10))
		next.ServeHTTP(w, r)
	})
}

// requestNumber returns the number of the HTTP request of an MCP request, or 0.
func requestNumber(extra *mcp.RequestExtra) int64 {
	if extra == nil || extra.Header == nil {
		return 0
	}
	n, err := strconv.ParseInt(extra.Header.Get(requestHeader), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// lookup returns the number and context of the HTTP request a tool call came in; ok is false
// when the call did not come over HTTP or its request is no longer served.
func (t *requestTracker) lookup(req *mcp.CallToolRequest) (int64, context.Context, bool) {
	if req == nil {
		return 0, nil, false
	}
	n := requestNumber(req.Extra)
	if n == 0 {
		return 0, nil, false
	}
	v, ok := t.live.Load(n)
	if !ok {
		return 0, nil, false
	}
	return n, v.(context.Context), true
}
