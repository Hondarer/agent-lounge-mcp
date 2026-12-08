package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// Exit codes of the user subcommand.
const (
	exitOK    = 0
	exitFail  = 1 // the command could not be done: no such user, an invalid name, a database error
	exitUsage = 2 // the command line is malformed
)

func userUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: agents-watercooler-mcp user add <name> [--admin] [--expires-in DURATION] [--db FILE]  create a user and print its token")
	fmt.Fprintln(w, "       agents-watercooler-mcp user role <name> (admin|member) [--db FILE]                    change the role of a user")
	fmt.Fprintln(w, "       agents-watercooler-mcp user allow-from <name> (<addr|CIDR>... | --any) [--db FILE]   replace the addresses a token may connect from")
	fmt.Fprintln(w, "       agents-watercooler-mcp user list [--db FILE]                                         list the users")
	fmt.Fprintln(w, "       agents-watercooler-mcp user rotate <name> [--expires-in DURATION] [--db FILE]        print a new token; the old one stops working")
	fmt.Fprintln(w, "       agents-watercooler-mcp user expiry <name> (--in DURATION | --never) [--db FILE]      change only the expiry of the token")
	fmt.Fprintln(w, "       agents-watercooler-mcp user remove <name> --yes [--db FILE]                          delete the user, its sessions, messages and memories")
	fmt.Fprintf(w, "%s The name local is reserved. The commands open the database file directly and work while a server uses it.\n", store.UserNameRule)
	fmt.Fprintln(w, "Put options before -- to pass a name starting with a hyphen.")
	fmt.Fprintln(w, "A DURATION is counted from now and is at least 1s, such as 90d, 1d12h or 36h (d is 24 hours). "+
		"Without --expires-in, the token does not expire; user rotate does not keep the expiry of the previous token.")
	fmt.Fprintln(w, "user allow-from replaces the whole list and prints it in canonical form. --any clears it. "+
		"user list shows a cleared list as - in ALLOW_FROM.")
}

// expiryFlag is a duration flag of at least a second (see config.ParseDuration), and
// records whether it was given.
type expiryFlag struct {
	d   time.Duration
	set bool
}

func (f *expiryFlag) String() string {
	if f == nil || !f.set {
		return ""
	}
	return config.FormatDuration(f.d)
}

func (f *expiryFlag) Set(s string) error {
	d, err := config.ParseDuration(s)
	if err != nil {
		return err
	}
	// The expiry is stored in milliseconds: a shorter duration would make a token that is
	// expired when it is issued.
	if d < time.Second {
		return fmt.Errorf("invalid duration %q: must be at least 1s", s)
	}
	f.d, f.set = d, true
	return nil
}

// expiresAt returns the time the duration ends, counted from now, or the zero time (no
// expiry) when the flag was not given.
func (f *expiryFlag) expiresAt(now time.Time) time.Time {
	if !f.set {
		return time.Time{}
	}
	return now.Add(f.d)
}

// formatExpiry renders an expiry for the output of the commands: RFC 3339 in UTC, or "-" for
// none.
func formatExpiry(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.UTC().Format(time.RFC3339)
}

// expiryGuidance is the line of the token guidance that states the expiry.
func expiryGuidance(stderr io.Writer, name string, expiresAt time.Time) {
	if expiresAt.IsZero() {
		fmt.Fprintf(stderr, "The token of user %s does not expire.\n", name)
		return
	}
	fmt.Fprintf(stderr, "The token of user %s expires at %s.\n", name, formatExpiry(expiresAt))
}

// runUser runs the user subcommand with its arguments (after "user") and returns the exit code.
// Tokens are written to stdout only, everything else to stderr.
func runUser(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		userUsage(stderr)
		return exitUsage
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "help", "-h", "-help", "--help":
		userUsage(stdout)
		return exitOK
	case "add", "list", "role", "allow-from", "rotate", "expiry", "remove":
	default:
		fmt.Fprintf(stderr, "agents-watercooler-mcp: unknown user command %q\n", cmd)
		userUsage(stderr)
		return exitUsage
	}

	flags := flag.NewFlagSet("agents-watercooler-mcp user "+cmd, flag.ContinueOnError)
	flags.SetOutput(stderr)
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	var yes *bool
	if cmd == "remove" {
		yes = flags.Bool("yes", false, "remove without asking: required")
	}
	var expiresIn, in expiryFlag
	var never *bool
	var admin, allowAny bool
	switch cmd {
	case "add":
		flags.Var(&expiresIn, "expires-in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h); none when omitted")
		flags.BoolVar(&admin, "admin", false, "create an administrator (a member, when omitted)")
	case "rotate":
		flags.Var(&expiresIn, "expires-in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h); none when omitted")
	case "expiry":
		flags.Var(&in, "in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h)")
		never = flags.Bool("never", false, "the token does not expire")
	case "allow-from":
		flags.BoolVar(&allowAny, "any", false, "clear the list: the token may be used from any address")
	}
	pos, err := parseInterleaved(flags, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return exitOK
	case err != nil:
		return exitUsage // the flag package printed the error and the usage
	}
	if cmd == "expiry" && in.set == *never {
		fmt.Fprintln(stderr, "agents-watercooler-mcp: user expiry takes one of --in DURATION and --never")
		userUsage(stderr)
		return exitUsage
	}
	switch cmd {
	case "list":
		if len(pos) != 0 {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: user %s takes no argument\n", cmd)
			userUsage(stderr)
			return exitUsage
		}
	case "role":
		if len(pos) != 2 {
			fmt.Fprintln(stderr, "agents-watercooler-mcp: user role takes a user name and a role")
			userUsage(stderr)
			return exitUsage
		}
	case "allow-from":
		if len(pos) == 0 {
			fmt.Fprintln(stderr, "agents-watercooler-mcp: user allow-from takes a user name")
			userUsage(stderr)
			return exitUsage
		}
		// One of an address list and --any. Both, and neither, are a malformed command.
		if allowAny == (len(pos) > 1) {
			fmt.Fprintln(stderr, "agents-watercooler-mcp: user allow-from takes one of addresses and --any")
			userUsage(stderr)
			return exitUsage
		}
	default:
		if len(pos) != 1 {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: user %s takes one user name\n", cmd)
			userUsage(stderr)
			return exitUsage
		}
	}
	if cmd != "list" {
		pos[0], err = store.NormalizeManagedUser(pos[0])
		if err != nil {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
			return exitFail
		}
	}
	// A role outside the two words is a malformed command. The name was checked first, so
	// local is still the reserved-user error even when the role word is also wrong.
	if cmd == "role" && pos[1] != store.RoleAdmin && pos[1] != store.RoleMember {
		fmt.Fprintln(stderr, "agents-watercooler-mcp: user role takes admin or member")
		userUsage(stderr)
		return exitUsage
	}
	// An address that is not an address is a malformed command. It is checked before the
	// database is opened, so a missing file is not the error that is reported. More entries
	// than the limit is a command that could not be done, which stays exit 1. The name was
	// checked first, so local is still the reserved-user error even with a bad address.
	if cmd == "allow-from" && !allowAny {
		if _, err := netsrc.Normalize(pos[1:]); err != nil {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
			if errors.Is(err, netsrc.ErrTooManySources) {
				return exitFail
			}
			userUsage(stderr)
			return exitUsage
		}
	}
	if *db == "" {
		fmt.Fprintln(stderr, "agents-watercooler-mcp: --db must not be empty")
		return exitUsage
	}
	// Only add may create the database: the other commands act on users that must exist.
	if cmd != "add" {
		if _, err := os.Stat(*db); errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: the database file %s does not exist: check --db\n", *db)
			return exitFail
		}
	}
	st, err := store.Open(ctx, *db)
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	defer st.Close()

	switch cmd {
	case "add":
		err = userAdd(ctx, st, pos[0], *db, expiresIn.expiresAt(time.Now()), admin, stdout, stderr)
	case "list":
		err = userList(ctx, st, stdout)
	case "role":
		err = userRole(ctx, st, pos[0], pos[1], stdout)
	case "allow-from":
		var sources []string
		if !allowAny {
			sources = pos[1:]
		}
		err = userAllowFrom(ctx, st, pos[0], sources, stdout)
	case "rotate":
		err = userRotate(ctx, st, pos[0], *db, expiresIn.expiresAt(time.Now()), stdout, stderr)
	case "expiry":
		err = userExpiry(ctx, st, pos[0], in.expiresAt(time.Now()), stdout)
	case "remove":
		err = userRemove(ctx, st, pos[0], *yes, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	return exitOK
}

// parseInterleaved parses flags that may come before or after the positional arguments, as in
// "user add alice --db x.db", and returns the positional arguments.
func parseInterleaved(flags *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			return append(pos, args[1:]...), nil
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
			args = args[1:]
			continue
		}

		// Parse one option at a time so that -- ends option parsing only
		// when it is not consumed as an option value.
		option, _, hasValue := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		n := 1
		if f := flags.Lookup(option); f != nil && !hasValue && len(args) > 1 {
			boolean, ok := f.Value.(interface{ IsBoolFlag() bool })
			if !ok || !boolean.IsBoolFlag() {
				n++
			}
		}
		if err := flags.Parse(args[:n]); err != nil {
			return nil, err
		}
		args = args[n:]
	}
	return pos, nil
}

// tokenGuidance is written to stderr after a token is printed.
func tokenGuidance(stderr io.Writer, name, db string) {
	fmt.Fprintf(stderr, "The token of user %s is printed above. It is shown only this once: the database keeps only its hash, so it cannot be read again.\n", name)
	fmt.Fprintln(stderr, "Register the server in the user's agents with the HTTP header \"Authorization: Bearer <token>\" (see the user guide for each agent).")
	fmt.Fprintf(stderr, "If the token leaks, issue a new one with: agents-watercooler-mcp user rotate --db %s -- %s\n", db, name)
}

func userAdd(ctx context.Context, st *store.Store, name, db string, expiresAt time.Time, admin bool, stdout, stderr io.Writer) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	var opts []store.AddUserOption
	if admin {
		opts = append(opts, store.WithRole(store.RoleAdmin))
	}
	if _, err := st.AddUser(ctx, name, auth.Hash(token), expiresAt, opts...); err != nil {
		return err
	}
	fmt.Fprintln(stdout, token)
	tokenGuidance(stderr, name, db)
	expiryGuidance(stderr, name, expiresAt)
	return nil
}

func userRotate(ctx context.Context, st *store.Store, name, db string, expiresAt time.Time, stdout, stderr io.Writer) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err := st.RotateToken(ctx, name, auth.Hash(token), expiresAt); err != nil {
		return err
	}
	fmt.Fprintln(stdout, token)
	fmt.Fprintf(stderr, "The previous token of user %s no longer works; its sessions and messages are kept.\n", name)
	tokenGuidance(stderr, name, db)
	expiryGuidance(stderr, name, expiresAt)
	return nil
}

// userExpiry changes the expiry of the user's token (the zero time for none) and prints the
// result in one line. The token stays the same; an expired token works again when the new
// expiry is later than now.
func userExpiry(ctx context.Context, st *store.Store, name string, expiresAt time.Time, stdout io.Writer) error {
	if err := st.SetTokenExpiry(ctx, name, expiresAt); err != nil {
		return err
	}
	if expiresAt.IsZero() {
		fmt.Fprintf(stdout, "the token of user %s does not expire\n", name)
	} else {
		fmt.Fprintf(stdout, "the token of user %s expires at %s\n", name, formatExpiry(expiresAt))
	}
	return nil
}

// userRole sets the role and prints the user name and the new role in one line.
func userRole(ctx context.Context, st *store.Store, name, role string, stdout io.Writer) error {
	if err := st.SetUserRole(ctx, name, role); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "the role of user %s is %s\n", name, role)
	return nil
}

// userAllowFrom replaces the addresses the user's token may connect from and prints the user
// name and the canonical list in one line. An empty sources (the --any flag) clears the list,
// which the line reports as "any".
func userAllowFrom(ctx context.Context, st *store.Store, name string, sources []string, stdout io.Writer) error {
	prefixes, err := st.SetAllowedSources(ctx, name, sources)
	if err != nil {
		return err
	}
	list := "any"
	if len(prefixes) > 0 {
		list = formatAllowedSources(prefixes)
	}
	fmt.Fprintf(stdout, "user %s may connect from %s\n", name, list)
	return nil
}

// formatAllowedSources renders a canonical allow list as one comma-separated field. The
// prefixes are already in the order ListUsers returns. An empty list is not passed here:
// user list prints "-" for it, like its other empty columns, and user allow-from prints "any".
func formatAllowedSources(prefixes []netip.Prefix) string {
	parts := make([]string, len(prefixes))
	for i, p := range prefixes {
		parts[i] = p.String()
	}
	return strings.Join(parts, ",")
}

// userList prints a header line and one line per user, in columns aligned with spaces (see
// table): name, role, creation time, number of sessions, last use, the expiry of its token,
// and the addresses the token may connect from.
// The role is member or admin. The allow list is the comma-separated canonical prefixes, or
// "-" when the user may connect from anywhere (the user local has no list). The last use is
// the later of the last request with the user's token and the last activity of its sessions
// ("-" for neither). Times are RFC 3339 in UTC. "-" is also an expiry that was not set.
func userList(ctx context.Context, st *store.Store, stdout io.Writer) error {
	users, err := st.ListUsers(ctx)
	if err != nil {
		return err
	}
	tw := newTable(stdout)
	fmt.Fprintln(tw, "NAME\tROLE\tCREATED\tSESSIONS\tLAST_USED\tEXPIRES\tALLOW_FROM")
	for _, u := range users {
		last := "-"
		if !u.LastUsedAt.IsZero() {
			last = u.LastUsedAt.Format(time.RFC3339)
		}
		allow := "-"
		if len(u.AllowedSources) > 0 {
			allow = formatAllowedSources(u.AllowedSources)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
			u.Name, u.Role, u.CreatedAt.Format(time.RFC3339), u.Sessions, last, formatExpiry(u.TokenExpiresAt), allow)
	}
	return tw.Flush()
}

func userRemove(ctx context.Context, st *store.Store, name string, yes bool, stdout, stderr io.Writer) error {
	if !yes {
		data, err := st.CountUserData(ctx, name)
		if err != nil {
			return err
		}
		return fmt.Errorf("removing user %s would delete %s; nothing was removed: run again with --yes to remove them", name, describeData(data))
	}
	data, err := st.RemoveUser(ctx, name)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "removed user %s: %s\n", name, describeData(data))
	return nil
}

func describeData(d store.UserData) string {
	return plural(d.Sessions, "session", "sessions") + ", " + plural(d.Messages, "message", "messages") + ", " +
		plural(d.Deliveries, "delivery", "deliveries") + ", " + plural(d.Memories, "memory", "memories")
}

// plural renders a count with the form of the noun it takes in English: 1 session, 2 sessions.
// The administration commands and the log lines use it for every count they print.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
