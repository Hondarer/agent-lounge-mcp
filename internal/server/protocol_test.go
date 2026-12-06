package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// rpcResponse is a JSON-RPC response, as the tests read it.
type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	} `json:"error"`
}

// rpc posts one JSON-RPC request to the MCP endpoint of base with the given headers and returns
// the HTTP response and the JSON-RPC response it carries (as JSON or in an event stream).
func rpc(t *testing.T, base, body string, header map[string]string) (*http.Response, rpcResponse) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, base+MCPPath, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	var out rpcResponse
	data := string(b)
	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		data = ""
		for _, line := range strings.Split(string(b), "\n") {
			if rest, ok := strings.CutPrefix(line, "data:"); ok {
				data = rest
			}
		}
	}
	kind := res.Header.Get("Content-Type")
	if (strings.HasPrefix(kind, "application/json") || strings.HasPrefix(kind, "text/event-stream")) && strings.TrimSpace(data) != "" {
		if err := json.Unmarshal([]byte(data), &out); err != nil {
			t.Fatalf("response %d %q: %v", res.StatusCode, b, err)
		}
	}
	return res, out
}

// protocolVersions are the protocol versions the server serves, newest first.
var protocolVersions = []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// meta2026 is the request metadata of a client of protocol 2026-07-28.
const meta2026 = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},` +
	`"io.modelcontextprotocol/clientInfo":{"name":"new-cli","version":"1"}}`

// toolResult is the result of tools/call, as the tests read it.
type toolResult struct {
	IsError           bool           `json:"isError"`
	StructuredContent map[string]any `json:"structuredContent"`
	Meta              map[string]any `json:"_meta"`
	Content           []struct {
		Text string `json:"text"`
	} `json:"content"`
}

// rawRequest returns the body and headers of a request of method with the given params (a JSON
// object without braces) under the protocol version, without initialize: the server keeps no
// state between requests.
func rawRequest(version, method, name, params string) (string, map[string]string) {
	h := map[string]string{"Mcp-Protocol-Version": version}
	if version >= "2026-07-28" {
		h["Mcp-Method"] = method
		if name != "" {
			h["Mcp-Name"] = name
		}
		if params != "" {
			params += ","
		}
		params += meta2026
	}
	return `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":{` + params + `}}`, h
}

// rawCall calls a tool with one raw request under the protocol version.
func rawCall(t *testing.T, base, version, tool string, args map[string]any) (*http.Response, toolResult) {
	t.Helper()
	a, _ := json.Marshal(args)
	body, h := rawRequest(version, "tools/call", tool, `"name":"`+tool+`","arguments":`+string(a))
	res, out := rpc(t, base, body, h)
	if out.Error != nil {
		t.Fatalf("%s under %s: error %+v", tool, version, out.Error)
	}
	var r toolResult
	if err := json.Unmarshal(out.Result, &r); err != nil {
		t.Fatalf("%s under %s: %s: %v", tool, version, out.Result, err)
	}
	return res, r
}

// connectVersion connects an SDK client asking for the protocol version.
func connectVersion(t *testing.T, endpoint, version string) *mcp.ClientSession {
	t.Helper()
	cs, err := testutil.NewClient(nil).Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: endpoint},
		&mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		t.Fatalf("connect with %s: %v", version, err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// Every protocol version is served, by SDK clients and by single raw requests: the tools work
// with the session key, and no response carries an Mcp-Session-Id.
func TestProtocolVersions(t *testing.T) {
	base := serveHTTP(t)
	for _, v := range protocolVersions {
		t.Run(v, func(t *testing.T) {
			cs := connectVersion(t, base+MCPPath, v)
			if r := cs.InitializeResult(); v < "2026-07-28" && (r == nil || r.ProtocolVersion != v) {
				t.Errorf("negotiated %+v", r)
			}
			name := "sdk-" + strings.ReplaceAll(v, "-", "")
			testutil.Call[joined](t, cs, "watercooler_join", map[string]any{"name": name})
			testutil.Call[sent](t, cs, "chat_send", map[string]any{"room": "watercooler", "body": "hello"})
			testutil.Call[inbox](t, cs, "chat_inbox", nil)

			raw := "raw-" + strings.ReplaceAll(v, "-", "")
			res, j := rawCall(t, base, v, "watercooler_join", map[string]any{"name": raw})
			key, _ := j.StructuredContent["session_key"].(string)
			if j.IsError || key == "" || res.Header.Get("Mcp-Session-Id") != "" {
				t.Fatalf("raw watercooler_join: %+v, session %q", j, res.Header.Get("Mcp-Session-Id"))
			}
			if _, w := rawCall(t, base, v, "watercooler_who", map[string]any{"session_key": key}); w.IsError {
				t.Errorf("raw watercooler_who: %+v", w)
			}
			_, m := rawCall(t, base, v, "watercooler_who", nil)
			if !m.IsError || m.Meta[tools.ReasonMetaKey] != tools.ReasonKeyMissing {
				t.Errorf("raw watercooler_who without a key: %+v", m)
			}
		})
	}
}

// The instructions come with initialize, and under 2026-07-28 with server/discover, which
// lists every version served.
func TestInstructionsAllVersions(t *testing.T) {
	base := serveHTTP(t)
	for _, v := range protocolVersions {
		var body string
		var h map[string]string
		if v >= "2026-07-28" {
			body, h = rawRequest(v, "server/discover", "", "")
		} else {
			body = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + v + `","capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}`
		}
		res, out := rpc(t, base, body, h)
		var r struct {
			ProtocolVersion   string   `json:"protocolVersion"`
			SupportedVersions []string `json:"supportedVersions"`
			Instructions      string   `json:"instructions"`
		}
		if out.Error != nil || json.Unmarshal(out.Result, &r) != nil {
			t.Fatalf("%s: status %d, error %+v", v, res.StatusCode, out.Error)
		}
		if !strings.Contains(r.Instructions, "session_key") || res.Header.Get("Mcp-Session-Id") != "" {
			t.Errorf("%s: instructions %q, session %q", v, r.Instructions, res.Header.Get("Mcp-Session-Id"))
		}
		if v >= "2026-07-28" && !slices.Equal(r.SupportedVersions, protocolVersions) {
			t.Errorf("supported versions %v, want %v", r.SupportedVersions, protocolVersions)
		}
		if v < "2026-07-28" && r.ProtocolVersion != v {
			t.Errorf("initialize with %s agreed to %s", v, r.ProtocolVersion)
		}
	}
}

// Only POST is served at the MCP endpoint: GET and DELETE get 405.
func TestGetAndDeleteNotAllowed(t *testing.T) {
	base := serveHTTP(t)
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		req, err := http.NewRequest(method, base+MCPPath, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Mcp-Session-Id", "anything")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s: status %d, want 405", method, res.StatusCode)
		}
	}
}
