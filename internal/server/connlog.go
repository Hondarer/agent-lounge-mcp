package server

import (
	"context"
	"log"
	"strings"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxClientInfoRunes bounds the client name and version in the connection diagnostics.
const maxClientInfoRunes = 64

// connLog writes the connection diagnostics of --log-connections, one line per event of a
// request to MCPPath:
//
//	request <n>: <method> protocol=<version>
//	request <n>: tools/call <tool> protocol=<version>
//	request <n>: client="<name>" version="<version>"   (initialize, and requests of 2026-07-28)
//	request <n>: join <m>                              (watercooler_join, and calls with a live key)
//
// They let a developer tell, for each agent, which protocol and client it uses and when it
// called which tool. <n> is the number of the HTTP request (see requestTracker). <m> numbers
// the session keys issued since the server started, so that the calls of one join can be told
// apart without writing the key, which would let anyone reading the output act as the session.
// The lines hold no tool arguments or results, so no key, message, memory, token, user or
// session name. Notifications are not written.
type connLog struct {
	logf func(format string, args ...any)
}

func newConnLog(logf func(string, ...any)) *connLog {
	if logf == nil {
		logf = log.Printf
	}
	return &connLog{logf: logf}
}

// clientRequest is implemented by every request the server receives. Under protocol versions
// that have an initialize handshake, the protocol comes from the request's HTTP header (or, for
// initialize, its parameters); under later ones (2026-07-28 and after), the client and
// protocol come from the metadata of each request.
type clientRequest interface {
	ClientInfo() *mcp.Implementation
	ProtocolVersion() string
}

// middleware writes the request and client lines of every request that came over HTTP.
func (c *connLog) middleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			n := requestNumber(req.GetExtra())
			if n == 0 || strings.HasPrefix(method, "notifications/") {
				return next(ctx, method, req)
			}
			var protocol string
			var client *mcp.Implementation
			if cr, ok := req.(clientRequest); ok {
				protocol, client = cr.ProtocolVersion(), cr.ClientInfo()
			}
			name := clean(method)
			if mcp.HasParams(req) {
				switch p := req.GetParams().(type) {
				case *mcp.InitializeParams:
					protocol, client = p.ProtocolVersion, p.ClientInfo
				case *mcp.CallToolParamsRaw:
					name += " " + clean(p.Name)
				case *mcp.CallToolParams:
					name += " " + clean(p.Name)
				}
			}
			c.logf("request %d: %s protocol=%s", n, name, clean(protocol))
			if client != nil {
				c.logf("request %d: client=%q version=%q", n, clean(client.Name), clean(client.Version))
			}
			return next(ctx, method, req)
		}
	}
}

// join writes that the request numbered request is a call of the join numbered join.
func (c *connLog) join(request, join int64) {
	c.logf("request %d: join %d", request, join)
}

// clean makes a value sent by the client safe to write on one line: it drops control
// characters, format characters (such as those that change the direction of text), line and
// paragraph separators and quotes, and keeps at most maxClientInfoRunes characters.
func clean(v string) string {
	var b strings.Builder
	n := 0
	for _, r := range v {
		if unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp, unicode.Cf) || r == '"' || r == '\'' || r == '`' || r == unicode.ReplacementChar {
			continue
		}
		if n == maxClientInfoRunes {
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}
