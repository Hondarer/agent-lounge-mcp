// Package testutil holds helpers shared by tests across packages. It must not import packages
// whose internal tests use it.
package testutil

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// Connect serves srv over in-memory transports and returns a connected client session that is
// closed when the test ends.
func Connect(t *testing.T, srv *mcp.Server, copts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := NewClient(copts).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cs.Close()
		ss.Wait()
	})
	return cs
}

// NewClient returns the client the Connect functions use: it keeps the session key, as an
// agent does. It remembers the session_key of the last successful watercooler_join result and adds
// it to the arguments of every later tool call except watercooler_help, watercooler_info and the
// admin_user tools, unless the call passes session_key itself (pass "" to call without a key).
func NewClient(copts *mcp.ClientOptions) *mcp.Client {
	c := mcp.NewClient(&mcp.Implementation{Name: "test"}, copts)
	var mu sync.Mutex
	var key string
	c.AddSendingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			p, ok := req.GetParams().(*mcp.CallToolParams)
			if method != "tools/call" || !ok || p == nil {
				return next(ctx, method, req)
			}
			if takesSessionKey(p.Name) {
				args, isMap := p.Arguments.(map[string]any)
				mu.Lock()
				k := key
				mu.Unlock()
				if _, given := args["session_key"]; !given && k != "" && (isMap || p.Arguments == nil) {
					args = maps.Clone(args)
					if args == nil {
						args = map[string]any{}
					}
					args["session_key"] = k
					p.Arguments = args
				}
			}
			res, err := next(ctx, method, req)
			if r, ok := res.(*mcp.CallToolResult); ok && err == nil && p.Name == "watercooler_join" && !r.IsError {
				if m, ok := r.StructuredContent.(map[string]any); ok {
					if k, ok := m["session_key"].(string); ok {
						mu.Lock()
						key = k
						mu.Unlock()
					}
				}
			}
			return res, err
		}
	})
	return c
}

// takesSessionKey reports whether the test client should pass the saved session key to tool.
// watercooler_help, watercooler_info and the administration tools (tools.AdminTools) work
// without a join.
func takesSessionKey(tool string) bool {
	switch tool {
	case "watercooler_help", "watercooler_info":
		return false
	default:
		return !slices.Contains(tools.AdminTools(), tool)
	}
}

// ConnectHTTP connects to the Streamable HTTP endpoint and returns a client session that is
// closed when the test ends.
func ConnectHTTP(t *testing.T, endpoint string) *mcp.ClientSession {
	t.Helper()
	return ConnectHTTPWith(t, endpoint, nil)
}

// ConnectHTTPWith is ConnectHTTP with client options.
func ConnectHTTPWith(t *testing.T, endpoint string, copts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	cs, err := NewClient(copts).
		Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// TokenClient returns an HTTP client that sends the Authorization header "Bearer <token>" with
// every request, as an agent registered with a token does. An empty token sends no header.
func TokenClient(token string) *http.Client {
	return &http.Client{Transport: tokenTransport{token: token}}
}

type tokenTransport struct{ token string }

func (t tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.token != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Authorization", "Bearer "+t.token)
	}
	return http.DefaultTransport.RoundTrip(req)
}

// ConnectToken connects to the Streamable HTTP endpoint with a token (see TokenClient) and
// returns the client session, closed when the test ends, or the connection error.
func ConnectToken(t *testing.T, endpoint, token string) (*mcp.ClientSession, error) {
	t.Helper()
	cs, err := NewClient(nil).
		Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: TokenClient(token)}, nil)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { cs.Close() })
	return cs, nil
}

// Text returns the first text content of a tool result.
func Text(res *mcp.CallToolResult) string {
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}

// Call calls a tool, fails the test on an error result, and decodes the structured output.
func Call[T any](t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) T {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s returned error: %v", name, Text(res))
	}
	var out T
	b, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// CallErr calls a tool, checks that it fails and returns the error text.
func CallErr(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatalf("%s %v should fail", name, args)
	}
	return Text(res)
}

// ToolSet returns the session's tool names as a set.
func ToolSet(t *testing.T, cs *mcp.ClientSession) map[string]bool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	set := map[string]bool{}
	for _, tool := range res.Tools {
		set[tool.Name] = true
	}
	return set
}

// WaitFor polls cond every 5ms until it holds, failing the test with msg after 5 seconds.
func WaitFor(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal(msg)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
