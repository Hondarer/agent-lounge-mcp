package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/version"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProtocolVersion is the MCP protocol version the CLI asks for. The server is stateless (no
// Mcp-Session-Id), so every command initializes anew; it costs one more request than a newer
// version would and works with every version the server supports.
const ProtocolVersion = "2025-11-25"

// Errors of a request that got no answer from the tool. The CLI exits with code 3 for them.
var (
	// ErrUnauthorized: the server answered 401; the token is wrong or was rotated.
	ErrUnauthorized = errors.New("the server refused the token (HTTP 401)")
	// ErrUnreachable: the request did not reach the server, or the server refused it before
	// running it.
	ErrUnreachable = errors.New("cannot reach the MCP server")
	// ErrOutcomeUnknown: the request was sent, but the connection broke before its result
	// arrived. The tool may or may not have run.
	ErrOutcomeUnknown = errors.New("the connection to the MCP server broke after the request was sent; the outcome is unknown")
)

// connectTimeout bounds the initialization and the listing of tools. Tool calls have no limit:
// chat_inbox waits on the server.
const connectTimeout = 15 * time.Second

// Client is one CLI command's connection to a registered server.
type Client struct {
	reg       *Registration
	transport *http.Transport
	session   *mcp.ClientSession
}

// Codes of the JSON-RPC errors the SDK makes itself (internal/jsonrpc2 of the SDK).
const (
	codeConnClosing = -32004
	codeRejected    = -32005
)

type observationKey struct{}

// observation records what happened to the HTTP requests of one MCP request.
type observation struct {
	wrote  atomic.Bool  // a request was written completely
	status atomic.Int32 // the status of the last response
	mu     sync.Mutex
	body   bytes.Buffer // the response bodies, read as the SDK reads them
}

// teeBody copies what is read from a response body to the observation.
type teeBody struct {
	io.ReadCloser
	o *observation
}

func (t teeBody) Read(p []byte) (int, error) {
	n, err := t.ReadCloser.Read(p)
	t.o.mu.Lock()
	t.o.body.Write(p[:n])
	t.o.mu.Unlock()
	return n, err
}

type roundTripper struct {
	token string
	next  http.RoundTripper
}

func (rt roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	o, _ := req.Context().Value(observationKey{}).(*observation)
	ctx := req.Context()
	if o != nil {
		ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
			WroteRequest: func(info httptrace.WroteRequestInfo) {
				if info.Err == nil {
					o.wrote.Store(true)
				}
			},
		})
	}
	req = req.Clone(ctx)
	if rt.token != "" {
		req.Header.Set("Authorization", "Bearer "+rt.token)
	}
	resp, err := rt.next.RoundTrip(req)
	if err == nil && o != nil {
		o.status.Store(int32(resp.StatusCode))
		resp.Body = teeBody{ReadCloser: resp.Body, o: o}
	}
	return resp, err
}

func observe(ctx context.Context) (context.Context, *observation) {
	o := new(observation)
	return context.WithValue(ctx, observationKey{}, o), o
}

// classify turns the error of an MCP request into the errors of this package. A JSON-RPC error
// from the server is returned as it is: the server answered.
func classify(ctx context.Context, o *observation, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	status := int(o.status.Load())
	if status == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	// The SDK reports its own failures as JSON-RPC errors too: "rejected by transport" when a
	// request was not delivered, "connection is closing" when the connection failed. Only an
	// error that came in a response is an answer of the server.
	var wire *jsonrpc.Error
	if errors.As(err, &wire) && status != 0 && wire.Code != codeConnClosing && wire.Code != codeRejected {
		return wire
	}
	if status != 0 && (status < 200 || status > 299) {
		return fmt.Errorf("%w: it answered HTTP %d %s", ErrUnreachable, status, http.StatusText(status))
	}
	if o.wrote.Load() {
		return ErrOutcomeUnknown
	}
	return fmt.Errorf("%w (%v)", ErrUnreachable, rootCause(err))
}

// rootCause returns the network error inside err, which names the failure without the
// wrappers of the SDK, or err.
func rootCause(err error) error {
	var op *net.OpError
	if errors.As(err, &op) {
		return op
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

// Dial initializes an MCP connection to the registered server. Close it when done.
func Dial(ctx context.Context, reg *Registration) (*Client, error) {
	base, _ := http.DefaultTransport.(*http.Transport)
	transport := base.Clone()
	httpClient := &http.Client{
		Transport:     roundTripper{token: reg.Token, next: transport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "agents-watercooler-mcp CLI", Version: version.Version}, &mcp.ClientOptions{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	connectCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	connectCtx, o := observe(connectCtx)
	session, err := client.Connect(connectCtx, &mcp.StreamableClientTransport{
		Endpoint: reg.URL, HTTPClient: httpClient, MaxRetries: -1, DisableStandaloneSSE: true,
	}, &mcp.ClientSessionOptions{ProtocolVersion: ProtocolVersion})
	if err != nil {
		transport.CloseIdleConnections()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		err = classify(connectCtx, o, err)
		if errors.Is(err, ErrOutcomeUnknown) || errors.Is(err, context.DeadlineExceeded) {
			// Initialization changes nothing on the server: its loss is plain unreachability.
			err = fmt.Errorf("%w (no answer to the initialization)", ErrUnreachable)
		}
		return nil, err
	}
	return &Client{reg: reg, transport: transport, session: session}, nil
}

// Tools lists the tools of the server.
func (c *Client) Tools(ctx context.Context) ([]*mcp.Tool, error) {
	listCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	listCtx, o := observe(listCtx)
	var tools []*mcp.Tool
	for tool, err := range c.session.Tools(listCtx, nil) {
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			err = classify(listCtx, o, err)
			if errors.Is(err, ErrOutcomeUnknown) || errors.Is(err, context.DeadlineExceeded) {
				err = fmt.Errorf("%w (no answer to the list of tools)", ErrUnreachable)
			}
			return nil, err
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

// Result is the result of a tool call.
type Result struct {
	*mcp.CallToolResult
	// Structured is the structured content as the server sent it, keys in their order, or nil
	// when the result has none.
	Structured json.RawMessage
}

// Call calls a tool once; it never sends the request again. A result with IsError is returned
// without an error. Cancelling ctx closes the HTTP request, which stops the tool on the server.
func (c *Client) Call(ctx context.Context, tool string, args any) (*Result, error) {
	callCtx, o := observe(ctx)
	result, err := c.session.CallTool(callCtx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return nil, classify(ctx, o, err)
	}
	r := &Result{CallToolResult: result}
	if result.StructuredContent != nil {
		o.mu.Lock()
		r.Structured = structuredOf(o.body.Bytes())
		o.mu.Unlock()
		if r.Structured == nil {
			// The SDK decoded the result from a body this package did not see whole: fall
			// back to its copy, whose keys are sorted.
			r.Structured, _ = json.Marshal(result.StructuredContent)
		}
	}
	return r, nil
}

// structuredOf returns the raw structured content of the tool result in the response bodies
// of a call: a JSON body, or the events of a text/event-stream body.
func structuredOf(body []byte) json.RawMessage {
	pick := func(message []byte) json.RawMessage {
		var m struct {
			Result *struct {
				Structured json.RawMessage `json:"structuredContent"`
			} `json:"result"`
		}
		if json.Unmarshal(message, &m) != nil || m.Result == nil {
			return nil
		}
		return m.Result.Structured
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return pick(trimmed)
	}
	var data bytes.Buffer
	flush := func() json.RawMessage {
		defer data.Reset()
		return pick(data.Bytes())
	}
	for line := range bytes.Lines(body) {
		line = bytes.TrimRight(line, "\r\n")
		if len(line) == 0 {
			if raw := flush(); raw != nil {
				return raw
			}
			continue
		}
		if value, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			data.Write(bytes.TrimPrefix(value, []byte(" ")))
			data.WriteByte('\n')
		}
	}
	return flush()
}

// Close ends the connection. The server keeps no state of it.
func (c *Client) Close() {
	_ = c.session.Close()
	c.transport.CloseIdleConnections()
}
