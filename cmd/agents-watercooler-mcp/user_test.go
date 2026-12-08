package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
	"github.com/hondarer/agents-watercooler-mcp/internal/server"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
)

// user runs the user subcommand and returns its exit code, stdout and stderr.
func user(args ...string) (int, string, string) {
	if len(args) > 0 && args[0] == "list" {
		return listed(userRaw, args...)
	}
	return userRaw(args...)
}

// userRaw runs the user subcommand without untabling its output.
func userRaw(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := runUser(context.Background(), args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

var tokenLine = regexp.MustCompile(`^awm_[A-Za-z0-9_-]{43}\n$`)

func TestUserCommands(t *testing.T) {
	db := filepath.Join(t.TempDir(), "watercooler.db")

	// Commands other than add need the database file.
	if code, _, stderr := user("list", "--db", db); code != 1 || !strings.Contains(stderr, "does not exist") {
		t.Errorf("list without a database: %d %q", code, stderr)
	}

	code, stdout, stderr := user("add", "alice", "--db", db)
	if code != 0 || !tokenLine.MatchString(stdout) || !strings.Contains(stderr, "only this once") || !strings.Contains(stderr, "Authorization: Bearer") {
		t.Fatalf("add: %d %q %q", code, stdout, stderr)
	}
	token := strings.TrimSpace(stdout)
	if strings.Contains(stderr, token) {
		t.Error("stderr repeats the token")
	}
	// Flags may come first.
	if code, stdout, _ := user("add", "--db", db, "bob"); code != 0 || !tokenLine.MatchString(stdout) {
		t.Errorf("add with --db first: %d %q", code, stdout)
	}

	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"add", "alice", "--db", db}, 1, "already exists"},
		{[]string{"add", "local", "--db", db}, 1, "reserved"},
		{[]string{"add", "Bad/Name", "--db", db}, 1, "invalid user name"},
		{[]string{"add", "--db", db}, 2, "one user name"},
		{[]string{"add", "a", "b", "--db", db}, 2, "one user name"},
		{[]string{"list", "x", "--db", db}, 2, "no argument"},
		{[]string{"add", "carol", "--yes", "--db", db}, 2, "not defined"},
		{[]string{"rotate", "nobody", "--db", db}, 1, "no such user"},
		{[]string{"rotate", "local", "--db", db}, 1, "reserved"},
		{[]string{"remove", "nobody", "--yes", "--db", db}, 1, "no such user"},
		{[]string{"remove", "local", "--yes", "--db", db}, 1, "reserved"},
		{[]string{"frobnicate"}, 2, "unknown user command"},
		{nil, 2, "usage"},
	} {
		code, stdout, stderr := user(tc.args...)
		if code != tc.code || !strings.Contains(stderr, tc.want) || stdout != "" {
			t.Errorf("%v: %d %q %q, want %d and %q", tc.args, code, stdout, stderr, tc.code, tc.want)
		}
	}

	// rotate prints a new token.
	code, stdout, _ = user("rotate", "alice", "--db", db)
	if code != 0 || !tokenLine.MatchString(stdout) || strings.TrimSpace(stdout) == token {
		t.Errorf("rotate: %d %q", code, stdout)
	}

	// list: tab-separated, without tokens or hashes.
	code, stdout, _ = user("list", "--db", db)
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if code != 0 || len(lines) != 3 || lines[0] != "NAME\tROLE\tCREATED\tSESSIONS\tLAST_USED\tEXPIRES\tALLOW_FROM" ||
		!strings.HasPrefix(lines[1], "alice\tmember\t") || !strings.HasSuffix(lines[1], "\t0\t-\t-\t-") || !strings.HasPrefix(lines[2], "bob\tmember\t") {
		t.Errorf("list: %d %q", code, stdout)
	}
	if strings.Contains(stdout, "awm_") {
		t.Error("list shows a token")
	}

	// remove without --yes shows the counts and removes nothing.
	code, stdout, stderr = user("remove", "bob", "--db", db)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "0 sessions, 0 messages, 0 deliveries, 0 memories") || !strings.Contains(stderr, "--yes") {
		t.Errorf("remove without --yes: %d %q %q", code, stdout, stderr)
	}
	code, stdout, _ = user("remove", "bob", "--yes", "--db", db)
	if code != 0 || stdout != "removed user bob: 0 sessions, 0 messages, 0 deliveries, 0 memories\n" {
		t.Errorf("remove: %d %q", code, stdout)
	}
	if _, stdout, _ = user("list", "--db", db); strings.Contains(stdout, "bob") {
		t.Errorf("bob is still listed: %q", stdout)
	}
}

// Administration: --admin, user role, and user allow-from. The list columns ROLE and
// ALLOW_FROM show the result. local is rejected with the reserved-user error.
func TestUserAdministration(t *testing.T) {
	db := filepath.Join(t.TempDir(), "watercooler.db")

	code, stdout, stderr := user("add", "ada", "--admin", "--db", db)
	if code != 0 || !tokenLine.MatchString(stdout) || !strings.Contains(stderr, "only this once") || strings.Contains(stderr, strings.TrimSpace(stdout)) {
		t.Fatalf("add --admin: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "ada"); cols[1] != "admin" || cols[6] != "-" {
		t.Errorf("list after add --admin: %q", cols)
	}
	// --admin may follow the name, and an expiry is unchanged.
	code, stdout, stderr = user("add", "carol", "--db", db, "--admin", "--expires-in", "1h")
	if code != 0 || !tokenLine.MatchString(stdout) || !strings.Contains(stderr, "expires at ") {
		t.Fatalf("add --admin --expires-in: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "carol"); cols[1] != "admin" || cols[5] == "-" {
		t.Errorf("admin with an expiry: %q", cols)
	}
	if code, stdout, _ := user("add", "--db", db, "erin"); code != 0 || !tokenLine.MatchString(stdout) {
		t.Fatalf("add member: %d %q", code, stdout)
	}
	if cols := listLine(t, db, "erin"); cols[1] != "member" || cols[6] != "-" {
		t.Errorf("member: %q", cols)
	}

	// role prints one line and accepts the role the user already has.
	if code, stdout, stderr = user("role", "ADA", "member", "--db", db); code != 0 || stdout != "the role of user ada is member\n" || stderr != "" {
		t.Fatalf("role member: %d %q %q", code, stdout, stderr)
	}
	if code, stdout, stderr = user("role", "--db", db, "ada", "member"); code != 0 || stdout != "the role of user ada is member\n" {
		t.Fatalf("role again: %d %q %q", code, stdout, stderr)
	}
	if code, stdout, stderr = user("role", "ada", "admin", "--db", db); code != 0 || stdout != "the role of user ada is admin\n" || stderr != "" {
		t.Fatalf("role admin: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "ada"); cols[1] != "admin" {
		t.Errorf("list after role: %q", cols)
	}

	// allow-from canonicalizes, drops duplicates, and prints one line. The list column is the
	// same text, or "-" when --any clears it.
	code, stdout, stderr = user("allow-from", "erin", "192.168.10.9/24", "::ffff:192.168.10.5", "192.168.10.5", "FD00::/8", "--db", db)
	want := "user erin may connect from 192.168.10.0/24,192.168.10.5/32,fd00::/8\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("allow-from: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "erin"); cols[6] != strings.TrimSuffix(strings.TrimPrefix(want, "user erin may connect from "), "\n") || cols[1] != "member" {
		t.Errorf("list after allow-from: %q", cols)
	}
	if code, stdout, stderr = user("allow-from", "erin", "--any", "--db", db); code != 0 || stdout != "user erin may connect from any\n" || stderr != "" {
		t.Fatalf("allow-from --any: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "erin"); cols[6] != "-" {
		t.Errorf("list after --any: %q", cols)
	}
	// A rejected value leaves the list that was stored.
	if code, _, _ = user("allow-from", "erin", "10.1.0.1", "--db", db); code != 0 {
		t.Fatal("allow-from 10.1.0.1")
	}
	code, stdout, stderr = user("allow-from", "erin", "10.9.9.9", "nope", "--db", db)
	if code != 2 || stdout != "" || !strings.Contains(stderr, "invalid address") || !strings.Contains(stderr, "usage:") {
		t.Fatalf("bad address: %d %q %q", code, stdout, stderr)
	}
	over := []string{"allow-from", "erin", "--db", db}
	for i := range netsrc.MaxSources + 1 {
		over = append(over, fmt.Sprintf("10.8.%d.%d", i/250, i%250))
	}
	code, stdout, stderr = user(over...)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "at most 64") || strings.Contains(stderr, "usage:") {
		t.Fatalf("too many: %d %q %q", code, stdout, stderr)
	}
	if cols := listLine(t, db, "erin"); cols[6] != "10.1.0.1/32" {
		t.Errorf("list after the rejected updates: %q", cols)
	}

	missing := filepath.Join(t.TempDir(), "none.db")
	// More than 64 entries is exit 1, and it is decided before the database is opened.
	overMissing := []string{"allow-from", "erin", "--db", missing}
	for i := range netsrc.MaxSources + 1 {
		overMissing = append(overMissing, fmt.Sprintf("10.7.%d.%d", i/250, i%250))
	}
	code, stdout, stderr = user(overMissing...)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "at most 64") || strings.Contains(stderr, "does not exist") || strings.Contains(stderr, "usage:") {
		t.Fatalf("too many before open: %d %q %q", code, stdout, stderr)
	}
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"role", "local", "admin", "--db", db}, 1, "reserved"},
		{[]string{"role", "LOCAL", "member", "--db", db}, 1, "reserved"},
		{[]string{"role", "local", "owner", "--db", db}, 1, "reserved"},
		{[]string{"allow-from", "local", "10.0.0.1", "--db", db}, 1, "reserved"},
		{[]string{"allow-from", "local", "nope", "--db", db}, 1, "reserved"},
		{[]string{"allow-from", "LOCAL", "--any", "--db", db}, 1, "reserved"},
		{[]string{"allow-from", "erin", "nope", "--db", missing}, 2, "invalid address"},
		{[]string{"allow-from", "erin", "10.0.0.1/33", "--db", missing}, 2, "invalid address"},
		{[]string{"role", "nobody", "admin", "--db", db}, 1, "no such user"},
		{[]string{"allow-from", "nobody", "--any", "--db", db}, 1, "no such user"},
		{[]string{"role", "ada", "owner", "--db", db}, 2, "admin or member"},
		{[]string{"role", "ada", "--db", db}, 2, "a user name and a role"},
		{[]string{"role", "ada", "admin", "extra", "--db", db}, 2, "a user name and a role"},
		{[]string{"allow-from", "--db", db}, 2, "takes a user name"},
		{[]string{"allow-from", "erin", "--db", db}, 2, "one of addresses and --any"},
		{[]string{"allow-from", "erin", "10.0.0.1", "--any", "--db", db}, 2, "one of addresses and --any"},
		{[]string{"allow-from", "erin", "--any", "10.0.0.1", "--db", db}, 2, "one of addresses and --any"},
		{[]string{"list", "--admin", "--db", db}, 2, "not defined"},
		{[]string{"role", "ada", "admin", "--db", missing}, 1, "does not exist"},
		{[]string{"allow-from", "erin", "--any", "--db", missing}, 1, "does not exist"},
	} {
		code, stdout, stderr := user(tc.args...)
		if code != tc.code || !strings.Contains(stderr, tc.want) || stdout != "" {
			t.Errorf("%v: %d %q %q, want %d and %q", tc.args, code, stdout, stderr, tc.code, tc.want)
		}
	}
	// The rejected role command did not change ada.
	if cols := listLine(t, db, "ada"); cols[1] != "admin" {
		t.Errorf("ada after the rejected role: %q", cols)
	}
	if _, stdout, _ := user("list", "--db", db); strings.Contains(stdout, "awm_") {
		t.Error("list shows a token")
	}

	if _, stdout, _ := user("help"); !strings.Contains(stdout, "user role <name> (admin|member)") ||
		!strings.Contains(stdout, "--admin") || !strings.Contains(stdout, "allow-from <name> (<addr|CIDR>... | --any)") {
		t.Errorf("usage: %q", stdout)
	}
	var top bytes.Buffer
	usage(&top)
	if !strings.Contains(top.String(), "user add|list|role|allow-from|rotate|remove") {
		t.Errorf("top-level usage:\n%s", top.String())
	}
}

// The user commands work on the database of a running server, and take effect on its next
// request: a server that requires a token accepts a token added while it runs, and rejects it
// after rotate and remove.
func TestUserCommandsWhileServing(t *testing.T) {
	logged := &syncBuffer{}
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	cfg := config.Default()
	cfg.Listen = "127.0.0.1:0"
	cfg.DBPath = filepath.Join(t.TempDir(), "watercooler.db")
	cfg.ShutdownTimeout = 100 * time.Millisecond
	cfg.RequireToken = true
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan net.Addr, 1)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, nil, cfg, ready) }()
	var addr net.Addr
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("serve stopped early: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		<-done
	})
	if !strings.Contains(logged.String(), "no user has a token yet") || strings.Contains(logged.String(), "without TLS") {
		t.Errorf("start-up log: %s", logged.String())
	}
	endpoint := "http://" + addr.String() + server.MCPPath

	if _, err := testutil.ConnectToken(t, endpoint, ""); err == nil {
		t.Fatal("connected without a token")
	}
	code, stdout, _ := user("add", "alice", "--db", cfg.DBPath)
	if code != 0 {
		t.Fatalf("add while serving: %d", code)
	}
	token := strings.TrimSpace(stdout)
	cs, err := testutil.ConnectToken(t, endpoint, token)
	if err != nil {
		t.Fatalf("token added while serving: %v", err)
	}
	type joinedUser struct {
		User string `json:"user"`
	}
	if j := testutil.Call[joinedUser](t, cs, "watercooler_join", map[string]any{"name": "a"}); j.User != "alice" {
		t.Errorf("user = %q", j.User)
	}

	_, stdout, _ = user("rotate", "alice", "--db", cfg.DBPath)
	if _, err := cs.ListTools(ctx, nil); err == nil {
		t.Error("the rotated token still works")
	}
	cs, err = testutil.ConnectToken(t, endpoint, strings.TrimSpace(stdout))
	if err != nil {
		t.Fatalf("new token: %v", err)
	}
	if code, stdout, _ := user("remove", "alice", "--yes", "--db", cfg.DBPath); code != 0 || !strings.Contains(stdout, "1 session,") {
		t.Errorf("remove while serving: %d %q", code, stdout)
	}
	if _, err := cs.ListTools(ctx, nil); err == nil {
		t.Error("the removed user's token still works")
	}
}

// Listening on an address other than loopback logs the warning once.
func TestServeRemoteWarning(t *testing.T) {
	if runtime.GOOS == "windows" {
		// Listening on all interfaces makes Windows Defender Firewall ask the user, and each
		// "allow" leaves a rule for the test binary, whose path changes with every build. The
		// warning does not depend on the OS; the other platforms check it.
		t.Skip("listening on 0.0.0.0 asks the Windows firewall")
	}
	logged := &syncBuffer{}
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	cfg := config.Default()
	cfg.Listen = "0.0.0.0:0"
	cfg.AllowRemote = true
	cfg.DBPath = filepath.Join(t.TempDir(), "watercooler.db")
	cfg.ShutdownTimeout = 100 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan net.Addr, 1)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, nil, cfg, ready) }()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("serve stopped early: %v", err)
	}
	cancel()
	<-done
	out := logged.String()
	want := "without TLS: tokens and messages travel unencrypted. Use it only on a trusted network, or put an HTTPS reverse proxy in front."
	if strings.Count(out, want) != 1 || !strings.Contains(out, "warning: listening on 0.0.0.0:") || !strings.Contains(out, "user add") {
		t.Errorf("log:\n%s", out)
	}
}
