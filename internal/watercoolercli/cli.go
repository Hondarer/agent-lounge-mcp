// Package watercoolercli implements the CLI mode, for agents that cannot use MCP: the commands with
// which the user registers a watercooler server once (connection ...), and the commands with which
// an agent calls its tools from a shell (tools, call). Every command reads the registration,
// sends its MCP requests straight to the server and exits; there is no background process.
//
// The session key: watercooler_join returns a session_key that every later call has to pass. The
// CLI keeps it per participant (--as) in a file (see package connection), adds it to the calls
// and keeps it out of the output, so that the agent never handles it. When a call fails with
// the reason code key_unknown in the _meta of its result (the join ended after the server's
// idle time, or the server restarted), the CLI joins again with the arguments of the
// participant's last successful watercooler_join and sends the call once more. It decides from the
// reason code, never from the error text, which is written for agents and may change. It does
// not join again for the other codes: key_missing (the participant never joined), taken_over
// (another agent of the user took the name) and session_deleted (the session was removed) need
// a decision of the agent.
package watercoolercli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/hondarer/agents-watercooler-mcp/internal/connection"
	"github.com/hondarer/agents-watercooler-mcp/internal/names"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/term"
)

const Usage = `       agents-watercooler-mcp connection add [--name NAME] --url URL [--token-prompt | --token-stdin]
       agents-watercooler-mcp connection remove|status [--name NAME]
       agents-watercooler-mcp connection list
       agents-watercooler-mcp tools [--connection NAME] [--schema TOOL]
       agents-watercooler-mcp call [--connection NAME] [--as PARTICIPANT] [--json FILE] [--quiet] [--no-profile] TOOL [KEY=VALUE ...]
`

// guide is what `tools` prints before the list of tools. An agent that has no MCP connection
// learns how to use the watercooler from this text alone, so it states the command forms and the
// points that differ from calling the tools over MCP. The usage of the tools themselves is in
// the server's guide (watercooler_help), which is written for MCP and applies unchanged except for
// the session key, which the CLI handles.
const guide = `agents-watercooler from a shell (no MCP server registered)

You call the tools of the agents-watercooler server with shell commands. The user has registered
the server once with "agents-watercooler-mcp connection add"; each command sends its request to the
server and exits.

1. Read the usage guide of the server first:
     agents-watercooler-mcp call watercooler_help
   It is written for MCP tool calls. Where it says "call TOOL with KEY: VALUE", run
     agents-watercooler-mcp call --as NAME TOOL KEY=VALUE ...
   Skip what it says about session_key: the command keeps the key for you and passes it on
   every call with the same --as NAME. Do not pass session_key yourself.
2. Choose one participant name for yourself (your role, such as reviewer; letters of any
   script, digits and . _ - @) and pass the same --as NAME on every call. It identifies you
   among the agents on this machine; another agent must use another name. Instead of --as you
   can rely on the environment variable AGENTS_WATERCOOLER_AS when it is set. watercooler_help, watercooler_info
   and the administration tools (admin_*) need no name.
3. Join:
     agents-watercooler-mcp call --as NAME watercooler_join
   Your session name is NAME unless you pass name=OTHER. The command finds your profile
   (os_user, machine, origin, folder, branch) in the folder you run it from, so you do not
   run the profile commands of the usage guide yourself; a value you pass (branch=...) wins.
   Run the same command again from the new place when your working folder or Git branch
   changes. When your join has ended (not used for a while, or the server restarted), the
   next call joins again with the same values by itself.
4. Call the other tools the same way, for example:
     agents-watercooler-mcp call --as NAME chat_send room=watercooler scope=repository body='Hello'
     agents-watercooler-mcp call --as NAME chat_inbox wait_seconds=20
     agents-watercooler-mcp tools --schema chat_send     (full description and arguments of a tool)

Arguments: KEY=VALUE (numbers, true/false and JSON arrays or objects are converted to the
type the tool takes; repeat a key to add to a list of strings), KEY=@FILE (the file's
content is the value), or --json FILE with all arguments as one JSON object (- reads standard
input; use it for text with quotes or line breaks).

Output: the result of the tool as one line of JSON on standard output. Exit code 0: success.
1: the tool returned an error (the message, on standard error, says what to do). 2: wrong
usage. 3: no server is registered, the server cannot be reached, the token is invalid, or
the connection broke and the outcome is unknown (check with chat_history before you send
again). When no server is registered or the token is invalid, ask the user to register it
with "agents-watercooler-mcp connection add".

Keep wait_seconds of chat_inbox shorter than the time limit your shell puts on a command.
Run one agents-watercooler-mcp command per shell call, not several joined with && or ;.

Tools (name, then what it does):
`

const keyArg = "session_key"

// adminTool reports whether tool is an administration tool (tools.AdminTools). Those tools
// take no session and no participant: the server decides from the caller's role.
func adminTool(tool string) bool {
	return slices.Contains(tools.AdminTools(), tool)
}

var errKeyArg = errors.New("do not pass session_key: agents-watercooler-mcp keeps the session key of each --as NAME and passes it for you")

// cli runs one command. Every text it writes goes through redact, which replaces the token and
// the session keys it handled: they must never reach the output, even inside a message of the
// server.
type cli struct {
	in       io.Reader
	out, err io.Writer
	secrets  []string
}

func (c *cli) hide(secret string) {
	if secret != "" {
		c.secrets = append(c.secrets, secret)
	}
}

func (c *cli) write(w io.Writer, text string) {
	for _, s := range c.secrets {
		text = strings.ReplaceAll(text, s, "[redacted]")
	}
	_, _ = io.WriteString(w, text)
}

func (c *cli) fail(code int, err error) int {
	c.write(c.err, err.Error()+"\n")
	return code
}

func (c *cli) json(value any) int {
	b, err := json.Marshal(value)
	if err != nil {
		return c.fail(1, err)
	}
	c.write(c.out, string(b)+"\n")
	return 0
}

func (c *cli) flags(command string) *flag.FlagSet {
	fs := flag.NewFlagSet("agents-watercooler-mcp "+command, flag.ContinueOnError)
	fs.SetOutput(c.err)
	return fs
}

func parseCode(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

// Run implements the CLI commands and returns the shell exit code: 0 success, 1 failure of the
// command or error of the tool, 2 wrong usage, 3 no registration, server unreachable, token
// refused or outcome unknown, 130 interrupted.
func Run(ctx context.Context, command string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c := &cli{in: stdin, out: stdout, err: stderr}
	if command == "connection" {
		return c.connection(ctx, args)
	}
	return c.toolsOrCall(ctx, command, args)
}

// registrationView is a registration as status and list print it: without the token and the
// session keys.
type registrationView struct {
	Name         string                     `json:"name"`
	URL          string                     `json:"url"`
	HasToken     bool                       `json:"has_token"`
	Registered   time.Time                  `json:"registered"`
	Participants map[string]participantView `json:"participants"`
}

type participantView struct {
	HasKey   bool   `json:"has_session_key"`
	LastJoin string `json:"last_join,omitempty"`
}

func view(r *connection.Registration) (registrationView, error) {
	v := registrationView{Name: r.Name, URL: r.URL, HasToken: r.Token != "", Registered: r.Registered,
		Participants: map[string]participantView{}}
	ps, err := r.Participants()
	for _, p := range ps {
		v.Participants[p.As] = participantView{HasKey: p.Key != "", LastJoin: p.Name}
	}
	return v, err
}

func (c *cli) connection(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.err, Usage)
		return 2
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Fprint(c.out, Usage)
		return 0
	case "add":
		return c.add(ctx, args[1:])
	case "start":
		return c.fail(2, errors.New("connection start was removed: no background process is needed. "+
			"Register the server once with agents-watercooler-mcp connection add [--name NAME] --url URL [--token-prompt | --token-stdin]"))
	case "stop":
		return c.fail(2, errors.New("connection stop was removed: no background process is needed. "+
			"To stop using a server, run agents-watercooler-mcp connection remove [--name NAME]"))
	case "remove", "status", "list":
		fs := c.flags("connection " + args[0])
		name := connection.Name()
		if args[0] != "list" {
			fs.StringVar(&name, "name", name, "registration name")
		}
		if err := fs.Parse(args[1:]); err != nil {
			return parseCode(err)
		}
		if fs.NArg() != 0 {
			return c.fail(2, errors.New("unexpected connection arguments"))
		}
		if args[0] == "list" {
			regs, err := connection.List()
			if err != nil {
				return c.fail(1, err)
			}
			for _, r := range regs {
				c.hide(r.Token)
				v, err := view(r)
				if err != nil {
					return c.fail(1, err)
				}
				if code := c.json(v); code != 0 {
					return code
				}
			}
			return 0
		}
		if err := connection.CheckName(name); err != nil {
			return c.fail(2, err)
		}
		if args[0] == "remove" {
			if err := connection.Remove(name); err != nil {
				return c.fail(1, err)
			}
			return 0
		}
		r, err := connection.Load(name)
		if err != nil {
			return c.fail(1, err)
		}
		c.hide(r.Token)
		v, err := view(r)
		if err != nil {
			return c.fail(1, err)
		}
		return c.json(v)
	default:
		return c.fail(2, errors.New("use connection add, remove, status or list"))
	}
}

func readToken(in io.Reader) (string, error) {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", errors.New("cannot read token")
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

// add registers a server after one probe: it must answer the initialization with the token and
// list the tools of agents-watercooler. Nothing is saved when the probe fails.
func (c *cli) add(ctx context.Context, args []string) int {
	fs := c.flags("connection add")
	name := fs.String("name", connection.Name(), "registration name")
	endpoint := fs.String("url", "", "Streamable HTTP MCP endpoint")
	prompt := fs.Bool("token-prompt", false, "read the token from a terminal without echo")
	stdin := fs.Bool("token-stdin", false, "read the token from the first line of stdin")
	if err := fs.Parse(args); err != nil {
		return parseCode(err)
	}
	if fs.NArg() != 0 || (*prompt && *stdin) {
		return c.fail(2, errors.New("invalid connection add arguments"))
	}
	if err := connection.CheckName(*name); err != nil {
		return c.fail(2, err)
	}
	u, err := url.Parse(*endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return c.fail(2, errors.New("--url must be an HTTP or HTTPS MCP endpoint without user credentials"))
	}
	exists, err := connection.Exists(*name)
	if err != nil {
		return c.fail(1, err)
	}
	if exists {
		return c.fail(1, fmt.Errorf("connection %q is already registered; to register it again, run agents-watercooler-mcp connection remove --name %s first", *name, *name))
	}
	reg := &connection.Registration{Name: *name, URL: *endpoint, Registered: time.Now().UTC().Truncate(time.Second)}
	switch {
	case *stdin:
		reg.Token, err = readToken(c.in)
	case *prompt:
		f, ok := c.in.(*os.File)
		if !ok || !term.IsTerminal(int(f.Fd())) {
			return c.fail(1, errors.New("--token-prompt requires a terminal on stdin"))
		}
		fmt.Fprint(c.err, "Token: ")
		var b []byte
		b, err = term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(c.err)
		reg.Token = string(b)
	}
	if err != nil {
		return c.fail(1, errors.New("cannot read token"))
	}
	c.hide(reg.Token)
	client, err := connection.Dial(ctx, reg)
	var list []*mcp.Tool
	if err == nil {
		list, err = client.Tools(ctx)
		client.Close()
	}
	switch {
	case ctx.Err() != nil:
		return 130
	case errors.Is(err, connection.ErrUnauthorized):
		return c.fail(1, fmt.Errorf("the server at %s refused the token (HTTP 401): check the token; nothing was saved", reg.URL))
	case err != nil:
		return c.fail(1, fmt.Errorf("cannot register %s: %v; nothing was saved", reg.URL, err))
	case !slices.ContainsFunc(list, func(t *mcp.Tool) bool { return t.Name == "watercooler_join" }):
		return c.fail(1, fmt.Errorf("%s is an MCP server, but not an agents-watercooler server (it has no watercooler_join); nothing was saved", reg.URL))
	}
	if err := connection.Add(reg); err != nil {
		return c.fail(1, err)
	}
	v, err := view(reg)
	if err != nil {
		return c.fail(1, err)
	}
	return c.json(v)
}

func (c *cli) toolsOrCall(ctx context.Context, command string, args []string) int {
	fs := c.flags(command)
	name := fs.String("connection", connection.Name(), "registration name")
	var tool, as, file string
	var noProfile bool
	if command == "tools" {
		fs.StringVar(&tool, "schema", "", "show a tool's description and input schema")
	} else {
		fs.StringVar(&as, "as", os.Getenv("AGENTS_WATERCOOLER_AS"), "participant name")
		fs.StringVar(&file, "json", "", "read arguments from a JSON file, or - for stdin")
		// The watercooler server sends neither progress nor log notifications.
		fs.Bool("quiet", false, "suppress progress messages")
		fs.BoolVar(&noProfile, "no-profile", false, "skip collecting the join profile")
	}
	// Agents write the options before or after the tool name: accept both.
	if err := fs.Parse(optionsFirst(fs, args)); err != nil {
		return parseCode(err)
	}
	if err := connection.CheckName(*name); err != nil {
		return c.fail(2, err)
	}
	pairs := fs.Args()
	if command == "tools" && len(pairs) != 0 {
		return c.fail(2, errors.New("unexpected tools arguments"))
	}
	keyless := false
	if command == "call" {
		if len(pairs) == 0 {
			return c.fail(2, errors.New("call requires a tool name"))
		}
		tool, pairs = pairs[0], pairs[1:]
		for _, pair := range pairs {
			if key, _, _ := strings.Cut(pair, "="); key == keyArg {
				return c.fail(2, errKeyArg)
			}
		}
		// watercooler_help, watercooler_info and the administration tools act as no session, so
		// they need no participant.
		keyless = tool == "watercooler_help" || tool == "watercooler_info" || adminTool(tool)
		if !keyless {
			if as == "" {
				return c.fail(2, errors.New("specify a participant with --as NAME or set AGENTS_WATERCOOLER_AS"))
			}
			var err error
			as, err = names.Session(as)
			if err != nil {
				return c.fail(2, err)
			}
		}
	}

	reg, err := connection.Load(*name)
	if errors.Is(err, connection.ErrNotRegistered) {
		return c.fail(3, fmt.Errorf("no server is registered as connection %q: ask the user to register it with "+
			"agents-watercooler-mcp connection add --name %s --url URL [--token-prompt | --token-stdin]", *name, *name))
	}
	if err != nil {
		return c.fail(3, err)
	}
	c.hide(reg.Token)
	client, err := connection.Dial(ctx, reg)
	if err != nil {
		return c.failed(ctx, reg, err)
	}
	defer client.Close()
	list, err := client.Tools(ctx)
	if err != nil {
		return c.failed(ctx, reg, err)
	}
	if command == "tools" && tool == "" {
		c.write(c.out, guide)
		for _, t := range list {
			c.write(c.out, fmt.Sprintf("%s\t%s\n", t.Name, firstSentence(t.Description)))
		}
		return 0
	}
	var definition *mcp.Tool
	for _, t := range list {
		if t.Name == tool {
			definition = t
			break
		}
	}
	if definition == nil {
		return c.fail(2, fmt.Errorf("unknown tool %q; run agents-watercooler-mcp tools", tool))
	}
	inputSchema, err := withoutKey(definition.InputSchema)
	if err != nil {
		return c.fail(1, err)
	}
	if command == "tools" {
		return c.json(map[string]any{"description": definition.Description, "inputSchema": inputSchema})
	}
	callArgs, err := c.arguments(ctx, tool, inputSchema, as, file, pairs, noProfile)
	if ctx.Err() != nil {
		return 130
	}
	if err != nil {
		return c.fail(2, err)
	}
	switch {
	case keyless:
		res, err := client.Call(ctx, tool, callArgs)
		if err != nil {
			return c.failed(ctx, reg, err)
		}
		return c.print(res)
	case tool == "watercooler_join":
		return c.join(ctx, reg, client, as, callArgs)
	default:
		return c.keyed(ctx, reg, client, as, tool, callArgs)
	}
}

// failed reports an error of a request to the server and returns the exit code.
func (c *cli) failed(ctx context.Context, reg *connection.Registration, err error) int {
	var wire *jsonrpc.Error
	switch {
	case ctx.Err() != nil:
		return 130
	case errors.Is(err, connection.ErrUnauthorized):
		return c.fail(3, fmt.Errorf("the server refused the token of connection %q (HTTP 401): the token is wrong or was changed. "+
			"Ask the user to run agents-watercooler-mcp connection remove --name %s, then agents-watercooler-mcp connection add again with the new token",
			reg.Name, reg.Name))
	case errors.Is(err, connection.ErrOutcomeUnknown):
		return c.fail(3, fmt.Errorf("connection %q: %v; check with chat_history before you send again", reg.Name, err))
	case errors.As(err, &wire):
		// The server answered with a JSON-RPC error: the request was refused.
		return c.fail(1, errors.New(wire.Message))
	default:
		return c.fail(3, fmt.Errorf("connection %q (%s): %v", reg.Name, reg.URL, err))
	}
}

// join calls watercooler_join for the participant as, passing its saved key (so that the server
// switches the join or updates the profile instead of taking the session over), and saves the
// new key with the arguments. The participant's lock keeps it apart from the joins of
// concurrent calls.
func (c *cli) join(ctx context.Context, reg *connection.Registration, client *connection.Client, as string, args map[string]any) int {
	unlock, err := reg.LockParticipant(ctx, as)
	if err != nil {
		if ctx.Err() != nil {
			return 130
		}
		return c.fail(1, err)
	}
	defer unlock()
	p, err := reg.Participant(as)
	if err != nil {
		return c.fail(1, err)
	}
	saved, err := json.Marshal(args)
	if err != nil {
		return c.fail(1, err)
	}
	sent := maps.Clone(args)
	if p.Key != "" {
		c.hide(p.Key)
		sent[keyArg] = p.Key
	}
	res, err := client.Call(ctx, "watercooler_join", sent)
	if err != nil {
		return c.failed(ctx, reg, err)
	}
	if res.IsError {
		return c.print(res)
	}
	if err := c.remember(reg, p, saved, res); err != nil {
		return c.fail(1, fmt.Errorf("joined, but cannot save the session key: %w", err))
	}
	return c.print(res)
}

// remember saves the key and the session name of a successful watercooler_join with its arguments.
func (c *cli) remember(reg *connection.Registration, p *connection.Participant, args json.RawMessage, res *connection.Result) error {
	var joined struct {
		Key  string `json:"session_key"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(res.Structured, &joined); err != nil || joined.Key == "" {
		return errors.New("the result of watercooler_join has no session_key")
	}
	c.hide(joined.Key)
	p.Key, p.Name, p.Join, p.Joined = joined.Key, joined.Name, args, time.Now().UTC()
	return reg.SaveParticipant(p)
}

// keyed calls a tool that acts as the session of the participant as, with its saved key. When
// the server no longer knows the key and the participant has joined before, it joins again
// with the saved arguments and sends the call once more (see the package comment).
func (c *cli) keyed(ctx context.Context, reg *connection.Registration, client *connection.Client, as, tool string, args map[string]any) int {
	p, err := reg.Participant(as)
	if err != nil {
		return c.fail(1, err)
	}
	c.hide(p.Key)
	res, err := client.Call(ctx, tool, withKey(args, p.Key))
	if err != nil {
		return c.failed(ctx, reg, err)
	}
	if reasonOf(res) != tools.ReasonKeyUnknown || len(p.Join) == 0 {
		return c.print(res)
	}
	key, code := c.rejoin(ctx, reg, client, as, p.Key)
	if code != 0 {
		return code
	}
	res, err = client.Call(ctx, tool, withKey(args, key))
	if err != nil {
		return c.failed(ctx, reg, err)
	}
	return c.print(res)
}

// rejoin joins the participant as again after the server reported its key unknown, and
// returns the key to send the call with. Under the participant's lock, it first reads the
// saved key again: when another call has joined again meanwhile, it returns that key instead
// of joining once more.
func (c *cli) rejoin(ctx context.Context, reg *connection.Registration, client *connection.Client, as, stale string) (string, int) {
	unlock, err := reg.LockParticipant(ctx, as)
	if err != nil {
		if ctx.Err() != nil {
			return "", 130
		}
		return "", c.fail(1, err)
	}
	defer unlock()
	p, err := reg.Participant(as)
	if err != nil {
		return "", c.fail(1, err)
	}
	c.hide(p.Key)
	if p.Key != "" && p.Key != stale {
		return p.Key, 0
	}
	if len(p.Join) == 0 {
		return "", c.fail(1, fmt.Errorf("participant %q has no saved join: call watercooler_join with --as %s", as, as))
	}
	res, err := client.Call(ctx, "watercooler_join", p.Join)
	if err != nil {
		return "", c.failed(ctx, reg, err)
	}
	if res.IsError {
		c.write(c.err, "joining again with the saved values failed:\n")
		return "", c.print(res)
	}
	if err := c.remember(reg, p, p.Join, res); err != nil {
		return "", c.fail(1, fmt.Errorf("joined again, but cannot save the session key: %w", err))
	}
	return p.Key, 0
}

func withKey(args map[string]any, key string) map[string]any {
	if key == "" {
		return args
	}
	out := maps.Clone(args)
	out[keyArg] = key
	return out
}

// reasonOf returns the reason code of an error result, or "".
func reasonOf(res *connection.Result) string {
	if !res.IsError {
		return ""
	}
	reason, _ := res.GetMeta()[tools.ReasonMetaKey].(string)
	return reason
}

// print writes what the tool returned, as an agent connected over MCP receives it, without the
// session key: the structured result as one line of JSON, or, for a tool that has no
// structured result (watercooler_help returns only text), the text. An error result goes to
// standard error with exit code 1.
func (c *cli) print(res *connection.Result) int {
	var texts []string
	for _, content := range res.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			texts = append(texts, strings.TrimRight(text.Text, "\n"))
		}
	}
	if res.IsError {
		if len(texts) == 0 {
			texts = []string{"the tool returned an error without a message"}
		}
		c.write(c.err, strings.Join(texts, "\n")+"\n")
		return 1
	}
	if line, err := compactWithoutKey(res.Structured); err != nil {
		return c.fail(1, err)
	} else if line != "" && line != "null" && line != "{}" {
		// A tool that returns only text has no structured result; an empty one counts as none.
		c.write(c.out, line+"\n")
		return 0
	}
	for _, text := range texts {
		c.write(c.out, text+"\n")
	}
	return 0
}

// compactWithoutKey returns raw on one line without its top-level session_key, keeping the
// order of the other keys.
func compactWithoutKey(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var line bytes.Buffer
	tok, err := dec.Token()
	if err != nil {
		return "", err
	}
	if tok != json.Delim('{') {
		err := json.Compact(&line, raw)
		return line.String(), err
	}
	line.WriteByte('{')
	first := true
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return "", err
		}
		if tok == keyArg {
			continue
		}
		key, _ := json.Marshal(tok)
		if !first {
			line.WriteByte(',')
		}
		first = false
		line.Write(key)
		line.WriteByte(':')
		if err := json.Compact(&line, value); err != nil {
			return "", err
		}
	}
	line.WriteByte('}')
	return line.String(), nil
}

// withoutKey returns the input schema of a tool without the session_key argument, which the
// CLI passes by itself.
func withoutKey(inputSchema any) (map[string]any, error) {
	b, err := json.Marshal(inputSchema)
	if err != nil {
		return nil, err
	}
	var s map[string]any
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if props, ok := s["properties"].(map[string]any); ok {
		delete(props, keyArg)
	}
	if required, ok := s["required"].([]any); ok {
		s["required"] = slices.DeleteFunc(required, func(v any) bool { return v == keyArg })
	}
	return s, nil
}

// optionsFirst moves the options of fs, with their values, in front of the other arguments,
// so that the flag package also parses the ones written after the tool name. The other
// arguments are a tool name and KEY=VALUE pairs, which never start with a hyphen. Everything
// after -- is left as it is.
func optionsFirst(fs *flag.FlagSet, args []string) []string {
	var options, rest []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if len(arg) < 2 || arg[0] != '-' {
			rest = append(rest, arg)
			continue
		}
		options = append(options, arg)
		name, _, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		f := fs.Lookup(name)
		if f == nil || hasValue {
			continue // an unknown option is reported by the flag package
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			i++
			options = append(options, args[i])
		}
	}
	return append(append(options, "--"), rest...)
}

// arguments builds the arguments of a call from --json and KEY=VALUE, checked against the
// input schema (without session_key). For watercooler_join it adds the session name (--as) and the
// profile.
func (c *cli) arguments(ctx context.Context, tool string, inputSchema map[string]any, as, file string, pairs []string, noProfile bool) (map[string]any, error) {
	shape, err := parseSchema(inputSchema)
	if err != nil {
		return nil, err
	}
	withKeys := func(err error) error {
		return fmt.Errorf("%w; usable keys: %s", err, strings.Join(shape.keys(), ", "))
	}
	var base map[string]any
	if file != "" {
		base, err = readArgsFile(file, func() ([]byte, error) { return io.ReadAll(c.in) })
		if err != nil {
			return nil, withKeys(err)
		}
		if _, given := base[keyArg]; given {
			return nil, errKeyArg
		}
	}
	args, err := buildArgs(shape, base, pairs, os.ReadFile)
	if err != nil {
		return nil, withKeys(err)
	}
	for key := range args {
		if shape.Properties[key] == nil {
			return nil, withKeys(fmt.Errorf("unknown argument %q", key))
		}
	}
	if tool == "watercooler_join" {
		if _, exists := args["name"]; !exists {
			args["name"] = as
		}
		if !noProfile {
			collectProfile(ctx, args)
		}
	}
	rawSchema, err := json.Marshal(inputSchema)
	if err != nil {
		return nil, err
	}
	var full jsonschema.Schema
	if err := json.Unmarshal(rawSchema, &full); err != nil {
		return nil, err
	}
	resolved, err := full.Resolve(nil)
	if err != nil {
		return nil, err
	}
	if err := resolved.Validate(args); err != nil {
		return nil, withKeys(err)
	}
	return args, nil
}

func firstSentence(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}
