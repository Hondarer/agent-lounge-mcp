package store

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
)

func TestUserRole(t *testing.T) {
	ctx := context.Background()
	s, _ := openLocal(t)

	local, err := s.EnsureLocalUser(ctx)
	if err != nil || local.Role != RoleMember || len(local.AllowedSources) != 0 {
		t.Fatalf("local = %+v, %v", local, err)
	}

	alice, err := s.AddUser(ctx, "Alice", "hash-a", time.Time{})
	if err != nil || alice.Role != RoleMember {
		t.Fatalf("add member: %+v, %v", alice, err)
	}
	admin, err := s.AddUser(ctx, "Ada", "hash-admin", time.Time{}, WithRole(RoleAdmin))
	if err != nil || admin.Role != RoleAdmin {
		t.Fatalf("add admin: %+v, %v", admin, err)
	}
	if _, err := s.AddUser(ctx, "carol", "hash-c", time.Time{}, WithRole("owner")); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("bad role: %v", err)
	}
	if n, err := s.TokenUserCount(ctx); err != nil || n != 2 {
		t.Fatalf("token users = %d, %v; the invalid role must not insert a row", n, err)
	}

	if u, err := s.UserByTokenHash(ctx, "hash-a"); err != nil || u.Role != RoleMember || u.ID != alice.ID {
		t.Errorf("lookup member = %+v, %v", u, err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-admin"); err != nil || u.Role != RoleAdmin {
		t.Errorf("lookup admin = %+v, %v", u, err)
	}

	if err := s.SetUserRole(ctx, "alice", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if got := userSummary(t, s, "alice").Role; got != RoleAdmin {
		t.Errorf("listed role = %q", got)
	}
	// The same role again is not a missing user.
	if err := s.SetUserRole(ctx, "alice", RoleAdmin); err != nil {
		t.Errorf("same role: %v", err)
	}
	if err := s.SetUserRole(ctx, "alice", RoleMember); err != nil {
		t.Fatal(err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-a"); err != nil || u.Role != RoleMember {
		t.Errorf("after member: %+v, %v", u, err)
	}
	// Rotating the token keeps the role.
	if err := s.SetUserRole(ctx, "ada", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if err := s.RotateToken(ctx, "ada", "hash-admin-2", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-admin-2"); err != nil || u.Role != RoleAdmin || u.ID != admin.ID {
		t.Errorf("role after rotate = %+v, %v", u, err)
	}

	for _, name := range []string{LocalUser, "LOCAL"} {
		if err := s.SetUserRole(ctx, name, RoleAdmin); !errors.Is(err, ErrReservedUser) {
			t.Errorf("role of %s: %v", name, err)
		}
	}
	if err := s.SetUserRole(ctx, "nobody", RoleAdmin); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("nobody: %v", err)
	}
	if err := s.SetUserRole(ctx, "alice", "Admin"); !errors.Is(err, ErrInvalidRole) {
		t.Errorf("bad role: %v", err)
	}
	if got := userSummary(t, s, LocalUser).Role; got != RoleMember {
		t.Errorf("local role = %q", got)
	}
}

func TestAllowedSources(t *testing.T) {
	ctx := context.Background()
	s, _ := openLocal(t)
	addUser(t, s, "alice")
	bob := addUser(t, s, "bob")

	got, err := s.SetAllowedSources(ctx, "Alice", []string{
		"192.168.10.9/24", "::ffff:192.168.10.5", "192.168.10.5", "FD00::/8",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"192.168.10.0/24", "192.168.10.5/32", "fd00::/8"}
	if texts := prefixTexts(got); !slices.Equal(texts, want) {
		t.Fatalf("normalized = %v", texts)
	}
	if stored := storedPrefixes(t, s, "alice"); !slices.Equal(stored, want) {
		t.Errorf("stored = %v", stored)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-alice"); err != nil || !slices.Equal(prefixTexts(u.AllowedSources), want) || u.Role != RoleMember {
		t.Errorf("lookup = %v, %v", prefixTexts(u.AllowedSources), err)
	}
	if listed := prefixTexts(userSummary(t, s, "alice").AllowedSources); !slices.Equal(listed, want) {
		t.Errorf("listed = %v", listed)
	}
	if len(userSummary(t, s, "bob").AllowedSources) != 0 || len(userSummary(t, s, LocalUser).AllowedSources) != 0 {
		t.Error("a user without a list was restricted")
	}

	// Replace drops what was not named again. Clearing leaves no restriction.
	if _, err := s.SetAllowedSources(ctx, "alice", []string{"10.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	if stored := storedPrefixes(t, s, "alice"); !slices.Equal(stored, []string{"10.0.0.1/32"}) {
		t.Errorf("replaced = %v", stored)
	}
	if _, err := s.SetAllowedSources(ctx, "alice", nil); err != nil {
		t.Fatal(err)
	}
	if stored := storedPrefixes(t, s, "alice"); len(stored) != 0 {
		t.Errorf("cleared with nil = %v", stored)
	}
	if _, err := s.SetAllowedSources(ctx, "alice", []string{}); err != nil {
		t.Fatal(err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-alice"); err != nil || len(u.AllowedSources) != 0 {
		t.Errorf("cleared lookup = %v, %v", prefixTexts(u.AllowedSources), err)
	}

	// A bad value or too many values changes nothing.
	if _, err := s.SetAllowedSources(ctx, "bob", []string{"10.1.0.1", "10.1.0.2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetAllowedSources(ctx, "bob", []string{"10.9.9.9", "nope"}); err == nil || !strings.Contains(err.Error(), "invalid address") {
		t.Fatalf("invalid: %v", err)
	}
	over := make([]string, netsrc.MaxSources+1)
	for i := range over {
		over[i] = fmt.Sprintf("10.2.%d.%d", i/256, i%256)
	}
	if _, err := s.SetAllowedSources(ctx, "bob", over); !errors.Is(err, netsrc.ErrTooManySources) {
		t.Fatalf("limit: %v", err)
	}
	if stored := storedPrefixes(t, s, "bob"); !slices.Equal(stored, []string{"10.1.0.1/32", "10.1.0.2/32"}) {
		t.Errorf("unchanged after the failures = %v", stored)
	}
	atLimit := over[:netsrc.MaxSources]
	if _, err := s.SetAllowedSources(ctx, "bob", atLimit); err != nil {
		t.Fatal(err)
	}
	if n := len(storedPrefixes(t, s, "bob")); n != netsrc.MaxSources {
		t.Errorf("at the limit: %d prefixes", n)
	}

	for _, name := range []string{LocalUser, "LOCAL"} {
		if _, err := s.SetAllowedSources(ctx, name, []string{"10.0.0.1"}); !errors.Is(err, ErrReservedUser) {
			t.Errorf("sources of %s: %v", name, err)
		}
	}
	if _, err := s.SetAllowedSources(ctx, "nobody", []string{"10.0.0.1"}); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("nobody: %v", err)
	}
	if n := len(storedPrefixes(t, s, LocalUser)); n != 0 {
		t.Errorf("local gained %d sources", n)
	}

	// The role and the allow list are independent, and removing the user deletes the list.
	if err := s.SetUserRole(ctx, "bob", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-bob"); err != nil || u.Role != RoleAdmin || len(u.AllowedSources) != netsrc.MaxSources {
		t.Errorf("role with sources = %+v, %v", u.Role, err)
	}
	if _, err := s.RemoveUser(ctx, "bob"); err != nil {
		t.Fatal(err)
	}
	// Count by id: the user row is gone, so a join would hide an allow list the cascade missed.
	var left int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM user_allowed_sources WHERE user_id = ?", bob.ID).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d sources of bob remain (%v)", left, err)
	}
}

// ListUsers carries the role and the allow list of every user in one result. A user with no
// rows, including local, has an empty list.
func TestListUsersRoleAndSources(t *testing.T) {
	ctx := context.Background()
	s, _ := openLocal(t)
	if _, err := s.AddUser(ctx, "alice", "hash-a", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddUser(ctx, "bob", "hash-b", time.Time{}, WithRole(RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetAllowedSources(ctx, "alice", []string{"10.0.0.0/8", "192.168.1.1"}); err != nil {
		t.Fatal(err)
	}
	users, err := s.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 || users[0].Name != "alice" || users[1].Name != "bob" || users[2].Name != LocalUser {
		t.Fatalf("names = %v", users)
	}
	if users[0].Role != RoleMember || !slices.Equal(prefixTexts(users[0].AllowedSources), []string{"10.0.0.0/8", "192.168.1.1/32"}) {
		t.Errorf("alice = %s %v", users[0].Role, prefixTexts(users[0].AllowedSources))
	}
	if users[1].Role != RoleAdmin || len(users[1].AllowedSources) != 0 {
		t.Errorf("bob = %s %v", users[1].Role, prefixTexts(users[1].AllowedSources))
	}
	if users[2].Role != RoleMember || len(users[2].AllowedSources) != 0 {
		t.Errorf("local = %s %v", users[2].Role, prefixTexts(users[2].AllowedSources))
	}
}

// A database of schema version 10 migrates to version 11: existing users become members and
// gain no allow list. The rows themselves stay.
func TestMigrateVersion10Roles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "watercooler.db")
	s, err := openUnmigrated(path)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := loadMigrations(schemaFS)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) < 11 {
		t.Fatal("no version 11 script")
	}
	if err := s.applyMigrations(ctx, ms[:10]); err != nil {
		s.Close()
		t.Fatal(err)
	}
	if v, err := s.SchemaVersion(ctx); err != nil || v != 10 {
		s.Close()
		t.Fatalf("seeded schema = %d, %v", v, err)
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, token_hash, created_at) VALUES
			(1, 'local', 'none:local', 10),
			(2, 'alice', 'hash-a', 11);`); err != nil {
		s.Close()
		t.Fatal(err)
	}
	before := dumpRows(t, s, []string{"SELECT id, name, token_hash, created_at FROM users ORDER BY id"})
	s.Close()

	s = open(t, path)
	if v, err := s.SchemaVersion(ctx); err != nil || v != len(ms) {
		t.Fatalf("schema version = %d, %v; want %d", v, err, len(ms))
	}
	if after := dumpRows(t, s, []string{"SELECT id, name, token_hash, created_at FROM users ORDER BY id"}); after != before {
		t.Errorf("user rows changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	var roles []string
	rows, err := s.db.QueryContext(ctx, "SELECT role FROM users ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			t.Fatal(err)
		}
		roles = append(roles, role)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(roles, []string{RoleMember, RoleMember}) {
		t.Errorf("roles = %v", roles)
	}
	var sources int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM user_allowed_sources").Scan(&sources); err != nil || sources != 0 {
		t.Errorf("sources = %d, %v", sources, err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-a"); err != nil || u.Name != "alice" || u.Role != RoleMember || len(u.AllowedSources) != 0 {
		t.Errorf("lookup after migration = %+v, %v", u, err)
	}
	local, err := s.EnsureLocalUser(ctx)
	if err != nil || local.ID != 1 || local.Role != RoleMember || len(local.AllowedSources) != 0 {
		t.Errorf("local after migration = %+v, %v", local, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE users SET role = 'owner' WHERE name = 'alice'"); err == nil {
		t.Error("the role check accepted a value other than member or admin")
	}
}

func prefixTexts(ps []netip.Prefix) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.String()
	}
	return out
}

func storedPrefixes(t *testing.T, s *Store, name string) []string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), `
		SELECT a.prefix FROM user_allowed_sources a JOIN users u ON u.id = a.user_id
		WHERE u.name = ? ORDER BY a.prefix`, name)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		out = append(out, text)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
