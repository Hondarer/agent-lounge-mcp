package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// newAdmin adds an administrator and returns its token.
func newAdmin(t *testing.T, sess Session, name string) string {
	t.Helper()
	token, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sess.Store.AddUser(context.Background(), name, auth.Hash(token), time.Time{}, store.WithRole(store.RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	return token
}

func mustConnect(t *testing.T, base, token string) *mcp.ClientSession {
	t.Helper()
	cs, err := testutil.ConnectToken(t, base+MCPPath, token)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func callText(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s: %s", name, testutil.Text(res))
	}
	return testutil.Text(res)
}

func userByName(t *testing.T, cs *mcp.ClientSession, name string) (tools.ListedUser, bool) {
	t.Helper()
	listed := testutil.Call[tools.UserListOutput](t, cs, "admin_user_list", nil)
	for _, u := range listed.Users {
		if u.Name == name {
			return u, true
		}
	}
	return tools.ListedUser{}, false
}

// The administration tools are listed for every caller. A member and the user local receive
// the same error from each of them. An administrator can list, change an expiry, preview and
// confirm a removal, and replace an allow list. Bad input is rejected, and local cannot be
// a target.
func TestAdminTools(t *testing.T) {
	base, sess := tokenServer(t, config.Default())
	ctx := context.Background()
	adminToken := newAdmin(t, sess, "ada")
	memberToken := newUser(t, sess, "bob")
	admin := mustConnect(t, base, adminToken)
	member := mustConnect(t, base, memberToken)
	local := testutil.ConnectHTTP(t, base+MCPPath)

	adminTools := tools.AdminTools()
	sets := map[string]map[string]bool{
		"admin":  testutil.ToolSet(t, admin),
		"member": testutil.ToolSet(t, member),
		"local":  testutil.ToolSet(t, local),
	}
	for _, name := range adminTools {
		if !sets["admin"][name] {
			t.Errorf("tool %s is not listed", name)
		}
	}
	if !slices.Equal(sortedKeys(sets["admin"]), sortedKeys(sets["member"])) || !slices.Equal(sortedKeys(sets["admin"]), sortedKeys(sets["local"])) {
		t.Errorf("tool lists differ: admin %v member %v local %v", sortedKeys(sets["admin"]), sortedKeys(sets["member"]), sortedKeys(sets["local"]))
	}

	// These arguments pass the schema and would fail later (both of a pair, a duration that is
	// too short, or the user local). The role is checked first, so each caller gets the same
	// sentence. The SDK rejects a value the schema does not allow before the tool runs.
	deniedArgs := map[string]map[string]any{
		"admin_user_list":       nil,
		"admin_user_expiry":     {"name": "local", "expires_in": "0s", "never": true},
		"admin_user_remove":     {"name": "local", "confirm": true},
		"admin_user_allow_from": {"name": "bob", "allow_from": []string{"10.0.0.1"}, "any": true},
	}
	for _, who := range []*mcp.ClientSession{member, local} {
		for _, tool := range adminTools {
			want := "only an administrator can use " + tool + ": ask the server administrator."
			if msg := testutil.CallErr(t, who, tool, deniedArgs[tool]); msg != want {
				t.Errorf("%s: %q", tool, msg)
			}
		}
	}

	// A role change takes effect on the next request.
	if err := sess.Store.SetUserRole(ctx, "ada", store.RoleMember); err != nil {
		t.Fatal(err)
	}
	if msg := testutil.CallErr(t, admin, "admin_user_list", nil); msg != "only an administrator can use admin_user_list: ask the server administrator." {
		t.Errorf("demoted: %q", msg)
	}
	if err := sess.Store.SetUserRole(ctx, "ada", store.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	if u, ok := userByName(t, admin, "bob"); !ok || u.Role != "member" || len(u.AllowFrom) != 0 || u.TokenExpiresAt != "" {
		t.Errorf("bob before changes: %+v", u)
	}
	if u, ok := userByName(t, admin, "local"); !ok || u.Role != "member" || len(u.AllowFrom) != 0 || u.TokenExpiresAt != "" {
		t.Errorf("local: %+v", u)
	}
	if u, ok := userByName(t, admin, "ada"); !ok || u.Role != "admin" {
		t.Errorf("ada: %+v", u)
	}
	if text := callText(t, admin, "admin_user_list", nil); strings.Contains(text, adminToken) || strings.Contains(text, memberToken) {
		t.Error("the list shows a token")
	}

	expiry := testutil.Call[tools.ExpiryOutput](t, admin, "admin_user_expiry", map[string]any{"name": "Bob", "expires_in": "1h"})
	if expiry.Name != "bob" {
		t.Errorf("expiry name %q", expiry.Name)
	}
	at, err := time.Parse(time.RFC3339, expiry.Expires)
	if err != nil || at.Before(time.Now().Add(59*time.Minute)) || at.After(time.Now().Add(61*time.Minute)) {
		t.Errorf("expiry %q", expiry.Expires)
	}
	// 1d12h is the duration syntax of user expiry --in (d is 24 hours). The value is trimmed.
	day := testutil.Call[tools.ExpiryOutput](t, admin, "admin_user_expiry", map[string]any{"name": "bob", "expires_in": " 1d12h "})
	at, err = time.Parse(time.RFC3339, day.Expires)
	if err != nil || at.Before(time.Now().Add(35*time.Hour)) || at.After(time.Now().Add(37*time.Hour)) {
		t.Errorf("1d12h: %q", day.Expires)
	}
	if got := testutil.Call[tools.ExpiryOutput](t, admin, "admin_user_expiry", map[string]any{"name": "bob", "never": true}); got.Expires != "never" || got.Name != "bob" {
		t.Errorf("never: %+v", got)
	}
	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"name": "bob", "expires_in": "1h", "never": true}, "admin_user_expiry takes one of expires_in and never"},
		{map[string]any{"name": "bob"}, "admin_user_expiry takes one of expires_in and never"},
		{map[string]any{"name": "bob", "expires_in": "0s"}, "at least 1s"},
		{map[string]any{"name": "bob", "expires_in": "500ms"}, "at least 1s"},
		{map[string]any{"name": "bob", "expires_in": "-1h"}, "must not be negative"},
		{map[string]any{"name": "bob", "expires_in": "soon"}, "invalid duration"},
		{map[string]any{"name": "local", "never": true}, "reserved"},
		{map[string]any{"name": "LOCAL", "never": true}, "reserved"},
		{map[string]any{"name": "nobody", "never": true}, "no such user"},
		{map[string]any{"name": "Bad/Name", "never": true}, "invalid user name"},
	} {
		if msg := testutil.CallErr(t, admin, "admin_user_expiry", tc.args); !strings.Contains(msg, tc.want) {
			t.Errorf("expiry %v: %q", tc.args, msg)
		}
	}

	allowed := testutil.Call[tools.AllowOutput](t, admin, "admin_user_allow_from", map[string]any{
		"name": "bob", "allow_from": []string{"192.168.10.9/24", "::ffff:192.168.10.5", "192.168.10.5", "FD00::/8"},
	})
	if allowed.Name != "bob" || !slices.Equal(allowed.AllowFrom, []string{"192.168.10.0/24", "192.168.10.5/32", "fd00::/8"}) {
		t.Errorf("allow: %+v", allowed)
	}
	// An administrator can change their own list. The address is this test's peer, so later
	// calls from the same client are still accepted.
	if got := testutil.Call[tools.AllowOutput](t, admin, "admin_user_allow_from", map[string]any{"name": "ada", "allow_from": []string{"127.0.0.1"}}); !slices.Equal(got.AllowFrom, []string{"127.0.0.1/32"}) {
		t.Errorf("own list: %+v", got)
	}
	if got := testutil.Call[tools.AllowOutput](t, admin, "admin_user_allow_from", map[string]any{"name": "bob", "any": true}); len(got.AllowFrom) != 0 {
		t.Errorf("any: %+v", got)
	}
	over := make([]string, 65)
	for i := range over {
		over[i] = fmt.Sprintf("10.%d.%d.1", i/256, i%256)
	}
	if _, err := sess.Store.SetAllowedSources(ctx, "bob", []string{"10.9.9.9"}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"name": "bob", "allow_from": []string{"10.0.0.1"}, "any": true}, "admin_user_allow_from takes one of allow_from and any"},
		{map[string]any{"name": "bob"}, "admin_user_allow_from takes one of allow_from and any"},
		{map[string]any{"name": "bob", "allow_from": []string{}}, "admin_user_allow_from takes one of allow_from and any"},
		{map[string]any{"name": "bob", "allow_from": []string{"nope"}}, "invalid address"},
		{map[string]any{"name": "bob", "allow_from": []string{"10.0.0.1:80"}}, "invalid address"},
		{map[string]any{"name": "bob", "allow_from": over}, "at most 64"},
		{map[string]any{"name": "local", "any": true}, "reserved"},
		{map[string]any{"name": "LOCAL", "allow_from": []string{"10.0.0.1"}}, "reserved"},
		{map[string]any{"name": "nobody", "any": true}, "no such user"},
	} {
		if msg := testutil.CallErr(t, admin, "admin_user_allow_from", tc.args); !strings.Contains(msg, tc.want) {
			t.Errorf("allow %v: %q", tc.args, msg)
		}
	}
	if u, ok := userByName(t, admin, "bob"); !ok || !slices.Equal(u.AllowFrom, []string{"10.9.9.9/32"}) {
		t.Errorf("a rejected allow-from changed the list to %+v", u)
	}
	if u, _ := userByName(t, admin, "bob"); u.TokenExpiresAt != "" {
		t.Errorf("bob still has an expiry %q", u.TokenExpiresAt)
	}
	// The preview joins bob from this test's peer. Clear the list that was left to prove a
	// rejected call changes nothing.
	if _, err := sess.Store.SetAllowedSources(ctx, "bob", nil); err != nil {
		t.Fatal(err)
	}

	// Join so the preview has a session to count. confirm false deletes nothing.
	bob := mustConnect(t, base, memberToken)
	testutil.Call[joined](t, bob, "watercooler_join", map[string]any{"name": "b"})
	// confirm omitted is the default: a preview, and nothing is deleted.
	omitted := testutil.Call[tools.RemoveOutput](t, admin, "admin_user_remove", map[string]any{"name": "bob"})
	if omitted.Removed || omitted.Name != "bob" || omitted.Sessions < 1 {
		t.Errorf("preview with confirm omitted: %+v", omitted)
	}
	preview := testutil.Call[tools.RemoveOutput](t, admin, "admin_user_remove", map[string]any{"name": "bob", "confirm": false})
	if preview != omitted {
		t.Errorf("confirm false: %+v, omitted %+v", preview, omitted)
	}
	if _, ok := userByName(t, admin, "bob"); !ok {
		t.Error("preview deleted the user")
	}
	gone := testutil.Call[tools.RemoveOutput](t, admin, "admin_user_remove", map[string]any{"name": "bob", "confirm": true})
	if !gone.Removed || gone.Sessions != preview.Sessions || gone.Messages != preview.Messages || gone.Deliveries != preview.Deliveries || gone.Memories != preview.Memories {
		t.Errorf("removed: %+v preview %+v", gone, preview)
	}
	if _, ok := userByName(t, admin, "bob"); ok {
		t.Error("the user remains after confirm")
	}
	if msg := testutil.CallErr(t, admin, "admin_user_remove", map[string]any{"name": "bob", "confirm": true}); !strings.Contains(msg, "no such user") {
		t.Errorf("second remove: %q", msg)
	}
	for _, name := range []string{"local", "LOCAL"} {
		if msg := testutil.CallErr(t, admin, "admin_user_remove", map[string]any{"name": name, "confirm": true}); !strings.Contains(msg, "reserved") {
			t.Errorf("remove %s: %q", name, msg)
		}
	}
	if _, ok := userByName(t, admin, "local"); !ok {
		t.Error("local was removed")
	}

	// An administrator can remove their own user. The next request with that token is rejected.
	if got := testutil.Call[tools.RemoveOutput](t, admin, "admin_user_remove", map[string]any{"name": "ada", "confirm": true}); !got.Removed || got.Name != "ada" {
		t.Errorf("self remove: %+v", got)
	}
	if status, _, body := post(t, base, map[string]string{"Authorization": "Bearer " + adminToken}); status != http.StatusUnauthorized {
		t.Errorf("token after self remove: %d %q", status, body)
	}
}

// The role of local does not follow the database. A row set to admin by SQL still comes
// back from EnsureLocalUser as a member, and an administration tool is refused. It is
// refused again when the user attached to the call has the role the row stores: the name
// is local.
func TestLocalMarkedAdminIsRefused(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "watercooler.db")
	st, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, err := st.EnsureLocalUser(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	res, err := db.ExecContext(ctx, "UPDATE users SET role = ? WHERE name = ?", store.RoleAdmin, store.LocalUser)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("updated %d rows, %v", n, err)
	}
	var stored string
	if err := db.QueryRowContext(ctx, "SELECT role FROM users WHERE name = ?", store.LocalUser).Scan(&stored); err != nil || stored != store.RoleAdmin {
		t.Fatalf("stored role = %q, %v", stored, err)
	}

	local, err := st.EnsureLocalUser(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if local.Name != store.LocalUser || local.Role != store.RoleMember {
		t.Fatalf("EnsureLocalUser = %+v", local)
	}
	if err := db.QueryRowContext(ctx, "SELECT role FROM users WHERE name = ?", store.LocalUser).Scan(&stored); err != nil || stored != store.RoleAdmin {
		t.Fatalf("row after EnsureLocalUser = %q, %v", stored, err)
	}

	cfg := config.Default()
	cfg.DBPath = path
	sess := Session{Store: st, LocalUser: local}
	s := New(cfg, sess)
	hs := httptest.NewServer(Handler(s, sess))
	t.Cleanup(hs.Close)
	cs := testutil.ConnectHTTP(t, hs.URL+MCPPath)
	want := "only an administrator can use admin_user_list: ask the server administrator."
	if msg := testutil.CallErr(t, cs, "admin_user_list", nil); msg != want {
		t.Errorf("tokenless: %q", msg)
	}

	// The attached user has the role the row stores. The name still refuses the tool.
	s.d.LocalUser.Role = store.RoleAdmin
	mem := testutil.Connect(t, s.MCP, nil)
	if msg := testutil.CallErr(t, mem, "admin_user_list", nil); msg != want {
		t.Errorf("role taken from the row: %q", msg)
	}
}
