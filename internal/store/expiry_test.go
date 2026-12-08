package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// userSummary returns the ListUsers entry of the user.
func userSummary(t *testing.T, s *Store, name string) UserSummary {
	t.Helper()
	users, err := s.ListUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if u.Name == name {
			return u
		}
	}
	t.Fatalf("no user %s", name)
	return UserSummary{}
}

// The expiry of a token: given when it is issued, judged by the store's clock from the expiry
// time on, changed without changing the token, and not carried over by a rotation.
func TestTokenExpiry(t *testing.T) {
	ctx := context.Background()
	s, _ := openLocal(t)
	now := time.UnixMilli(1_800_000_000_000).UTC()
	s.SetClock(func() time.Time { return now })
	expiry := now.Add(time.Hour)

	if _, err := s.AddUser(ctx, "alice", "hash-a", expiry); err != nil {
		t.Fatal(err)
	}
	addUser(t, s, "bob") // no expiry
	if got := userSummary(t, s, "alice").TokenExpiresAt; !got.Equal(expiry) {
		t.Errorf("listed expiry = %v, want %v", got, expiry)
	}
	if got := userSummary(t, s, "bob").TokenExpiresAt; !got.IsZero() {
		t.Errorf("bob's expiry = %v", got)
	}
	if got := userSummary(t, s, LocalUser).TokenExpiresAt; !got.IsZero() {
		t.Errorf("local's expiry = %v", got)
	}

	check := func(when string, want error) {
		t.Helper()
		_, err := s.UserByTokenHash(ctx, "hash-a")
		if !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", when, err, want)
		}
	}
	now = expiry.Add(-time.Millisecond)
	check("just before the expiry", nil)
	now = expiry
	check("at the expiry", ErrTokenExpired)
	// The other users are not affected.
	if _, err := s.UserByTokenHash(ctx, "hash-bob"); err != nil {
		t.Errorf("bob: %v", err)
	}

	// Extended: the same token is valid again. Never: no expiry.
	if err := s.SetTokenExpiry(ctx, "alice", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	check("after the extension", nil)
	if err := s.SetTokenExpiry(ctx, "alice", time.Time{}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(10000 * time.Hour)
	check("without an expiry", nil)
	if got := userSummary(t, s, "alice").TokenExpiresAt; !got.IsZero() {
		t.Errorf("listed expiry after never = %v", got)
	}
	for _, name := range []string{"nobody", LocalUser, "Bad/Name"} {
		if err := s.SetTokenExpiry(ctx, name, now); err == nil {
			t.Errorf("expiry of %s was accepted", name)
		}
	}
	if err := s.SetTokenExpiry(ctx, "nobody", now); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("nobody: %v", err)
	}

	// Rotate with an expiry, then without: the second token does not keep the first's expiry.
	if err := s.RotateToken(ctx, "alice", "hash-a2", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := userSummary(t, s, "alice").TokenExpiresAt; !got.Equal(now.Add(time.Minute)) {
		t.Errorf("expiry after rotate = %v", got)
	}
	if _, err := s.UserByTokenHash(ctx, "hash-a"); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("old token after rotate: %v", err)
	}
	if err := s.RotateToken(ctx, "alice", "hash-a3", time.Time{}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	if _, err := s.UserByTokenHash(ctx, "hash-a3"); err != nil {
		t.Errorf("rotated without an expiry: %v", err)
	}
	if got := userSummary(t, s, "alice").TokenExpiresAt; !got.IsZero() {
		t.Errorf("expiry after rotate without one = %v", got)
	}

	// Removed: the token matches no user. It is not reported as expired.
	if _, err := s.RemoveUser(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByTokenHash(ctx, "hash-a3"); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("removed: %v", err)
	}
	// local never has a valid token.
	if _, err := s.UserByTokenHash(ctx, "none:local"); !errors.Is(err, ErrNoSuchUser) {
		t.Errorf("local: %v", err)
	}
}

// The last use of a user is the later of the last use of its token and the last activity of
// its sessions. local is never recorded: its last use stays that of its sessions.
func TestTokenLastUse(t *testing.T) {
	ctx := context.Background()
	s, local := openLocal(t)
	now := time.UnixMilli(1_800_000_000_000).UTC()
	s.SetClock(func() time.Time { return now })
	alice := addUser(t, s, "alice")
	if got := userSummary(t, s, "alice").LastUsedAt; !got.IsZero() {
		t.Errorf("new user: %v", got)
	}

	// Recorded without a session.
	if err := s.RecordTokenUse(ctx, alice.ID); err != nil {
		t.Fatal(err)
	}
	if got := userSummary(t, s, "alice").LastUsedAt; !got.Equal(now) {
		t.Errorf("token only: %v, want %v", got, now)
	}
	// A later session activity wins.
	now = now.Add(time.Hour)
	join(t, s, alice.ID, "work")
	if got := userSummary(t, s, "alice").LastUsedAt; !got.Equal(now) {
		t.Errorf("later session: %v, want %v", got, now)
	}
	// A later token use wins.
	now = now.Add(time.Hour)
	if err := s.RecordTokenUse(ctx, alice.ID); err != nil {
		t.Fatal(err)
	}
	if got := userSummary(t, s, "alice").LastUsedAt; !got.Equal(now) {
		t.Errorf("later token use: %v, want %v", got, now)
	}

	// local: nothing recorded, its sessions decide.
	if got := userSummary(t, s, LocalUser).LastUsedAt; !got.IsZero() {
		t.Errorf("local without sessions: %v", got)
	}
	joinedAt := now
	join(t, s, local, "l")
	now = now.Add(time.Hour)
	if err := s.RecordTokenUse(ctx, local); err != nil {
		t.Fatal(err)
	}
	if got := userSummary(t, s, LocalUser).LastUsedAt; !got.Equal(joinedAt) {
		t.Errorf("local: %v, want %v", got, joinedAt)
	}
	var stored sql.NullInt64
	if err := s.db.QueryRowContext(ctx, "SELECT last_used_at FROM users WHERE id = ?", local).Scan(&stored); err != nil || stored.Valid {
		t.Errorf("local's last_used_at = %v, %v", stored, err)
	}
	// A removed user is ignored.
	if err := s.RecordTokenUse(ctx, 9999); err != nil {
		t.Errorf("missing user: %v", err)
	}
}

// A database of schema version 5 migrates to the latest version: the data stays, every user
// gets no expiry and no recorded use, and the expiry works.
func TestMigrateVersion5(t *testing.T) {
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
	if len(ms) < 6 {
		t.Fatal("no version 6 script")
	}
	if err := s.applyMigrations(ctx, ms[:5]); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, token_hash, created_at) VALUES (1, 'local', 'none:local', 10), (2, 'alice', 'hash-a', 11);
		INSERT INTO rooms (id, scope, user_id, repository, name, created_at) VALUES (2, 'user', 1, '', 'watercooler', 11), (3, 'user', 2, '', 'watercooler', 11);
		INSERT INTO sessions (id, user_id, name, agent, created_at, last_seen_at) VALUES (1, 1, 'l', 'claude', 12, 20), (2, 2, 'a', '', 13, 21);
		INSERT INTO messages (id, scope, scope_id, sender_session_id, to_session_id, room_id, body, sent_at, sender_agent) VALUES
			(1, 'user', 'alice', 2, NULL, 3, 'room', 30, '');
		INSERT INTO memories (id, scope, scope_id, user_id, body, created_at, updated_at, created_user, created_session, updated_user, updated_session) VALUES
			(1, 'user', 'alice', 2, 'kept', 40, 40, 'alice', 'a', 'alice', 'a');`)
	if err != nil {
		t.Fatal(err)
	}
	dump := func() string {
		return dumpRows(t, s, []string{
			"SELECT id, name, token_hash, created_at FROM users ORDER BY id", "SELECT id, user_id, name, agent, created_at, last_seen_at, os_user, machine, origin, folder, repository FROM sessions ORDER BY id",
			"SELECT * FROM rooms ORDER BY id", "SELECT * FROM messages ORDER BY id",
			"SELECT id, scope, scope_id, user_id, title, body, pinned, created_at, updated_at, accessed_at, access_count, created_user, created_session, created_agent, updated_user, updated_session, updated_agent FROM memories ORDER BY id",
		})
	}
	before := dump()
	s.Close()

	s = open(t, path)
	if v, _ := s.SchemaVersion(ctx); v != len(ms) {
		t.Fatalf("schema version = %d, want %d", v, len(ms))
	}
	if after := dump(); after != before {
		t.Errorf("data changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE token_expires_at IS NULL AND last_used_at IS NULL").Scan(&n); err != nil || n != 2 {
		t.Errorf("users without expiry and last use = %d, %v", n, err)
	}
	if u, err := s.UserByTokenHash(ctx, "hash-a"); err != nil || u.Name != "alice" {
		t.Errorf("lookup after migration: %+v, %v", u, err)
	}
	if got := userSummary(t, s, "alice"); !got.TokenExpiresAt.IsZero() || !got.LastUsedAt.Equal(fromMillis(21)) {
		t.Errorf("listed after migration: %+v", got)
	}
	s.SetClock(func() time.Time { return fromMillis(100) })
	if err := s.SetTokenExpiry(ctx, "alice", fromMillis(100)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByTokenHash(ctx, "hash-a"); !errors.Is(err, ErrTokenExpired) {
		t.Errorf("expired after migration: %v", err)
	}
}
