// Package server assembles agents-watercooler-mcp's MCP server and its HTTP endpoints.
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
	"github.com/hondarer/agents-watercooler-mcp/internal/version"
)

// joinPollInterval is how often WaitForJoins checks whether joins remain.
const joinPollInterval = 50 * time.Millisecond

// HTTP paths served by Handler.
const (
	MCPPath    = "/mcp"     // MCP over Streamable HTTP
	HealthPath = "/healthz" // liveness check for scripts and reverse proxies
)

// Session holds what a server uses besides its configuration.
type Session struct {
	Store *store.Store
	// LocalUser is the user of requests without a token on a server that does not require
	// one (see store.EnsureLocalUser).
	LocalUser store.User
}

// Server is the MCP server of agents-watercooler-mcp with its tools.
type Server struct {
	MCP *mcp.Server
	d   *tools.Deps
	cfg config.Config
	// requests numbers the HTTP requests to MCPPath (see requestTracker).
	requests *requestTracker
	// conns writes the connection diagnostics; nil unless cfg.LogConnections.
	conns *connLog
}

// New creates the MCP server with all tools registered.
func New(cfg config.Config, sess Session) *Server {
	// The store enforces the limits that the tools state.
	sess.Store.SetLimits(cfg.Limits())
	sess.Store.SetRetentionPolicies(cfg.RetentionPolicies())
	requests := newRequestTracker()
	d := &tools.Deps{Cfg: cfg, Store: sess.Store, LocalUser: sess.LocalUser, HTTPRequest: requests.lookup}
	impl := &mcp.Implementation{Name: "agents-watercooler-mcp", Title: "agents-watercooler-mcp", Version: version.Version}
	registry := tools.Prepare(d)
	// An empty Capabilities keeps the SDK from declaring the logging capability, which it does
	// when the option is nil: the server sends no log notifications. The stop reaches agents as
	// the error of their tool calls (see BeginShutdown), which is all the CLIs pass on; none of
	// the CLIs checked sets a log level, and MCP deprecates logging from protocol 2026-07-28.
	// The SDK adds the tools capability from the registered tools.
	s := mcp.NewServer(impl, &mcp.ServerOptions{
		Instructions: tools.Instructions(d),
		Capabilities: &mcp.ServerCapabilities{},
	})
	registry.Register(s)
	srv := &Server{MCP: s, d: d, cfg: cfg, requests: requests}
	if cfg.LogConnections {
		srv.conns = newConnLog(nil)
		d.LogJoin = srv.conns.join
		s.AddReceivingMiddleware(srv.conns.middleware())
	}
	return srv
}

// BeginShutdown tells agents that the server is stopping. The HTTP server must keep accepting
// requests afterwards (see WaitForJoins), so that agents get this message rather than a
// connection error and /healthz reports "stopping". From now on every tool call fails
// with tools.ShutdownMessage, and chat_inbox calls that wait for messages return it at once.
//
// The error of a tool call is the only notice: MCP has no notification that a client must
// pass on to its model, so an agent that is waiting for an instruction learns of the stop from
// its next tool call.
func (s *Server) BeginShutdown() {
	s.d.BeginShutdown()
}

// WaitForJoins is the grace period after BeginShutdown: it returns when no join remains live
// (see tools.Deps.Joined) or when ctx is done, whichever comes first. During it, tool calls
// answer with the shutdown error. A server without joined agents returns at once.
func (s *Server) WaitForJoins(ctx context.Context) {
	ticker := time.NewTicker(joinPollInterval)
	defer ticker.Stop()
	for s.d.Joined() {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Handler serves s over Streamable HTTP at MCPPath and a liveness check at HealthPath.
//
// A request to MCPPath passes, in order: the cross-origin check, the Host check (checkHost),
// authentication (authenticate), the attachment of its user for the SDK (attachUser) and the
// numbering of the request (requestTracker), before it reaches the SDK. HealthPath needs no
// token: it reports no user data.
func Handler(s *Server, sess Session) http.Handler {
	mux := http.NewServeMux()
	// The SDK's own Host check (DNS rebinding protection) accepts only loopback names on a
	// loopback connection, which would reject a reverse proxy's Host; checkHost replaces it.
	//
	// The handler is stateless: it keeps no state for each connection, issues no
	// Mcp-Session-Id, and answers GET and DELETE with 405 Method Not Allowed. The Go SDK
	// (v1.9.0) serves protocol 2026-07-28 only on such a handler; the protocol versions before
	// it (2025-11-25, 2025-06-18, 2025-03-26 and 2024-11-05) are served there too. Since there
	// is no connection to bind a join to, a join is bound to the session key that watercooler_join
	// returns (see tools/presence.go), and it ends after cfg.ConnectionIdle without calls.
	//
	// PropagateRequestCancellation cancels a tool call when its HTTP request closes, under
	// 2026-07-28. For the earlier versions the tools watch the request themselves (see
	// requestTracker).
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.MCP },
		&mcp.StreamableHTTPOptions{Stateless: true, PropagateRequestCancellation: true, DisableLocalhostProtection: true})
	mux.Handle(MCPPath, checkHost(s.cfg, authenticate(s.cfg, sess, attachUser(s.requests.track(mcpHandler)))))
	mux.HandleFunc("GET "+HealthPath, func(w http.ResponseWriter, r *http.Request) {
		health(r.Context(), w, sess, s.d.Stopping(), s.d.WaitingCalls())
	})
	// Agents are not browsers: reject cross-origin browser requests, which could otherwise
	// reach a server on the loopback interface from any web page.
	return http.NewCrossOriginProtection().Handler(mux)
}

// health answers the liveness check. While the server stops, the state is "stopping". waiting
// is the number of chat_inbox calls waiting for messages now; scripts use it to know that a
// call has started to wait before they send.
func health(ctx context.Context, w http.ResponseWriter, sess Session, stopping bool, waiting int) {
	w.Header().Set("Content-Type", "application/json")
	v, err := sess.Store.SchemaVersion(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"state": "error", "error": err.Error()})
		return
	}
	state := "ok"
	if stopping {
		state = "stopping"
	}
	json.NewEncoder(w).Encode(map[string]any{"state": state, "version": version.Version, "schema_version": v, "waiting": waiting})
}
