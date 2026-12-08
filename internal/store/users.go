package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"time"

	watercoolernames "github.com/hondarer/agents-watercooler-mcp/internal/names"
)

// User is a user of the watercooler: the owner of sessions, identified by a token (or, for the user
// local, by the absence of one).
type User struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	// Role is RoleMember or RoleAdmin. The server reads it on the user of a request
	// (UserByTokenHash, or the user local from EnsureLocalUser) when it decides who may
	// call the administration tools. EnsureLocalUser reports local as a member even when
	// the stored row says otherwise. Joining, chat and memory do not use it.
	Role string
	// AllowedSources are the canonical networks the user's token may connect from, in
	// lexicographic order of their text. Empty means every address is allowed. The user
	// local has none: a connection without a token is not restricted by an allow list.
	AllowedSources []netip.Prefix
}

// UserSummary is a user as listed by ListUsers.
type UserSummary struct {
	User
	Sessions int
	// LastUsedAt is the later of the last request authenticated with the user's token
	// (RecordTokenUse) and the last activity of its sessions; zero when it has neither.
	LastUsedAt time.Time
	// TokenExpiresAt is the expiry of the user's token; zero for a token without one (and for
	// the user local, which has no token).
	TokenExpiresAt time.Time
}

// UserData counts the data that belongs to a user and is deleted with it.
type UserData struct {
	Sessions int
	// Messages are the messages sent by the user's sessions or addressed to one of them.
	Messages int
	// Deliveries are the delivery records of those messages and of the messages to the
	// user's sessions.
	Deliveries int
	// Memories are the memories of the user's own scope (user). Memories its sessions wrote in
	// a repository scope belong to that scope and stay.
	Memories int
}

// Errors of the user functions.
var (
	ErrNoSuchUser   = errors.New("no such user")
	ErrUserExists   = errors.New("the user already exists")
	ErrReservedUser = errors.New("the user local is reserved for connections without a token")
	// ErrTokenExpired is returned by UserByTokenHash for a token whose expiry has passed.
	ErrTokenExpired = errors.New("the token has expired")
	// ErrInvalidRole is returned when a role is not RoleMember or RoleAdmin. The comparison
	// is exact: the stored values are the two words the schema allows.
	ErrInvalidRole = errors.New("the role must be member or admin")
)

const (
	// RoleMember is an ordinary user. New users have this role, and so does the user local,
	// which cannot be given another one.
	RoleMember = "member"
	// RoleAdmin is an administrator. Only the administration commands change a role.
	RoleAdmin = "admin"
)

// expired reports whether a token with the expiry (milliseconds, NULL for none) has expired at
// now: from the expiry time on, the token is not accepted.
func expired(expiresAt sql.NullInt64, now time.Time) bool {
	return expiresAt.Valid && millis(now) >= expiresAt.Int64
}

// nullMillis stores a time as milliseconds, and the zero time as NULL.
func nullMillis(t time.Time) sql.NullInt64 {
	if t.IsZero() {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: millis(t), Valid: true}
}

// UserNameRule describes the form of a user name.
const UserNameRule = watercoolernames.UserRule

// ValidateUserName checks whether name can be used for a managed user.
func ValidateUserName(name string) error {
	_, err := NormalizeManagedUser(name)
	return err
}

// NormalizeManagedUser normalizes a user name and rejects the reserved local account.
func NormalizeManagedUser(name string) (string, error) {
	name, err := watercoolernames.User(name)
	if err != nil {
		return "", err
	}
	if name == LocalUser {
		return "", ErrReservedUser
	}
	return name, nil
}

// userOptions is the optional part of AddUser.
type userOptions struct {
	role string
}

// AddUserOption adjusts the user AddUser creates. Callers that pass none create a member,
// which is the default role, so existing call sites stay valid.
type AddUserOption func(*userOptions)

// WithRole sets the role of the new user. RoleAdmin creates an administrator. Any other
// value makes AddUser fail with ErrInvalidRole, and no row is inserted.
func WithRole(role string) AddUserOption {
	return func(o *userOptions) { o.role = role }
}

// AddUser creates a user with the hash of its token (see package auth) and the watercooler room of
// its space. The token expires at expiresAt; the zero time means that it does not expire.
// The role is RoleMember unless WithRole says otherwise.
func (s *Store) AddUser(ctx context.Context, name, tokenHash string, expiresAt time.Time, opts ...AddUserOption) (User, error) {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return User{}, err
	}
	name = normalized
	options := userOptions{role: RoleMember}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	if options.role != RoleMember && options.role != RoleAdmin {
		return User{}, fmt.Errorf("add user %q: %w", name, ErrInvalidRole)
	}
	var u User
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE name = ?", name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrUserExists
		}
		now := millis(s.now())
		res, err := tx.ExecContext(ctx, "INSERT INTO users (name, token_hash, created_at, token_expires_at, role) VALUES (?, ?, ?, ?, ?)",
			name, tokenHash, now, nullMillis(expiresAt), options.role)
		if err != nil {
			return err
		}
		if u.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		u.Name, u.CreatedAt, u.Role = name, fromMillis(now), options.role
		_, err = tx.ExecContext(ctx,
			"INSERT INTO rooms (scope, user_id, name, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
			ScopeUser, u.ID, WatercoolerRoom, now)
		return err
	})
	if err != nil {
		return User{}, fmt.Errorf("add user %q: %w", name, err)
	}
	return u, nil
}

// RotateToken replaces the token hash of the user. The previous token stops working at once;
// the user's sessions and messages stay. The new token expires at expiresAt (the zero time for
// no expiry): the expiry of the previous token is not carried over.
func (s *Store) RotateToken(ctx context.Context, name, tokenHash string, expiresAt time.Time) error {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return fmt.Errorf("rotate the token of %q: %w", name, err)
	}
	name = normalized
	res, err := s.db.ExecContext(ctx, "UPDATE users SET token_hash = ?, token_expires_at = ? WHERE name = ?",
		tokenHash, nullMillis(expiresAt), name)
	if err != nil {
		return fmt.Errorf("rotate the token of %q: %w", name, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("rotate the token of %q: %w", name, err)
	} else if n == 0 {
		return fmt.Errorf("rotate the token of %q: %w", name, ErrNoSuchUser)
	}
	return nil
}

// UserByTokenHash returns the user whose token has the hash, including its role and the
// addresses it may connect from. ErrNoSuchUser when no user has the hash, and ErrTokenExpired
// when the token's expiry has passed by the store's clock. The role and the allow list travel
// with the user so the server can decide the request without a second lookup.
func (s *Store) UserByTokenHash(ctx context.Context, tokenHash string) (User, error) {
	var u User
	var created int64
	var expiresAt sql.NullInt64
	// local has no token: its marker must never match, whatever the caller passes.
	err := s.db.QueryRowContext(ctx, "SELECT id, name, role, created_at, token_expires_at FROM users WHERE token_hash = ? AND name <> ?",
		tokenHash, LocalUser).Scan(&u.ID, &u.Name, &u.Role, &created, &expiresAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return User{}, ErrNoSuchUser
	case err != nil:
		return User{}, fmt.Errorf("look up the token: %w", err)
	}
	if expired(expiresAt, s.now()) {
		return User{}, ErrTokenExpired
	}
	u.CreatedAt = fromMillis(created)
	sources, err := loadAllowedSources(ctx, s.db, u.ID)
	if err != nil {
		return User{}, fmt.Errorf("look up the token: %w", err)
	}
	u.AllowedSources = sources
	return u, nil
}

// SetUserRole changes the role of the user to role (RoleMember or RoleAdmin). The user local
// is rejected: it has no token, and a connection without one must not become an administrator.
// Setting the role the user already has succeeds.
func (s *Store) SetUserRole(ctx context.Context, name, role string) error {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return fmt.Errorf("change the role of %q: %w", name, err)
	}
	if role != RoleMember && role != RoleAdmin {
		return fmt.Errorf("change the role of %q: %w", normalized, ErrInvalidRole)
	}
	// Setting the role the user already has succeeds. A zero row count is not enough to
	// report a missing user: look the name up before returning ErrNoSuchUser.
	err = s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE users SET role = ? WHERE name = ?", role, normalized)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE name = ?", normalized).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNoSuchUser
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("change the role of %q: %w", normalized, err)
	}
	return nil
}

// SetTokenExpiry changes the expiry of the user's token to expiresAt (the zero time for no
// expiry) and keeps the token. A token whose expiry has passed is accepted again once the new
// expiry is later than the current time.
func (s *Store) SetTokenExpiry(ctx context.Context, name string, expiresAt time.Time) error {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return fmt.Errorf("change the token expiry of %q: %w", name, err)
	}
	name = normalized
	res, err := s.db.ExecContext(ctx, "UPDATE users SET token_expires_at = ? WHERE name = ?", nullMillis(expiresAt), name)
	if err != nil {
		return fmt.Errorf("change the token expiry of %q: %w", name, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("change the token expiry of %q: %w", name, err)
	} else if n == 0 {
		return fmt.Errorf("change the token expiry of %q: %w", name, ErrNoSuchUser)
	}
	return nil
}

// RecordTokenUse records the current time of the store's clock as the last use of the token of
// the user with the ID (see ListUsers). The user local has no token and is never recorded; a
// user that no longer exists is ignored.
func (s *Store) RecordTokenUse(ctx context.Context, userID int64) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE users SET last_used_at = ? WHERE id = ? AND name <> ?",
		millis(s.now()), userID, LocalUser); err != nil {
		return fmt.Errorf("record the use of the token: %w", err)
	}
	return nil
}

// ListUsers returns every user, in name order, with the number of its sessions, its last use
// (the later of the last use of its token and the last activity of its sessions), the expiry
// of its token, its role and the addresses it may connect from.
func (s *Store) ListUsers(ctx context.Context) ([]UserSummary, error) {
	// last_used_at stays NULL for the user local, so its last use is that of its sessions.
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.name, u.role, u.created_at, count(s.id),
			max(coalesce(u.last_used_at, 0), coalesce(max(s.last_seen_at), 0)), coalesce(u.token_expires_at, 0)
		FROM users u LEFT JOIN sessions s ON s.user_id = u.id
		GROUP BY u.id ORDER BY u.name`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	var users []UserSummary
	for rows.Next() {
		var u UserSummary
		var created, lastUsed, expiresAt int64
		if err := rows.Scan(&u.ID, &u.Name, &u.Role, &created, &u.Sessions, &lastUsed, &expiresAt); err != nil {
			return nil, fmt.Errorf("list users: %w", err)
		}
		u.CreatedAt = fromMillis(created)
		if lastUsed != 0 {
			u.LastUsedAt = fromMillis(lastUsed)
		}
		if expiresAt != 0 && u.Name != LocalUser {
			u.TokenExpiresAt = fromMillis(expiresAt)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	// Release the rows before the next query. One connection may still be reading them, and
	// the pool must be free to read the allow lists.
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	sources, err := loadAllAllowedSources(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	for i := range users {
		users[i].AllowedSources = sources[users[i].ID]
	}
	return users, nil
}

// TokenUserCount returns the number of users that have a token, that is every user but local.
func (s *Store) TokenUserCount(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE name <> ?", LocalUser).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

// CountUserData counts what RemoveUser would delete.
func (s *Store) CountUserData(ctx context.Context, name string) (UserData, error) {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return UserData{}, fmt.Errorf("user %q: %w", name, err)
	}
	name = normalized
	var data UserData
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var err error
		data, err = countUserData(ctx, tx, name)
		return err
	})
	if err != nil {
		return UserData{}, fmt.Errorf("user %q: %w", name, err)
	}
	return data, nil
}

func countUserData(ctx context.Context, tx *sql.Tx, name string) (UserData, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE name = ?", name).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return UserData{}, ErrNoSuchUser
	case err != nil:
		return UserData{}, err
	}
	d, err := countSessionData(ctx, tx, "SELECT id FROM sessions WHERE user_id = ?", id)
	if err != nil {
		return UserData{}, err
	}
	err = tx.QueryRowContext(ctx, "SELECT count(*) FROM memories WHERE user_id = ?", id).Scan(&d.Memories)
	return d, err
}

// RemoveUser deletes the user with its sessions, the messages they sent or that were addressed
// to them, the delivery records of those, the memories of its user scope, and the activity row
// of that user scope. It returns what it deleted. Connections of the user are rejected from
// their next request, since the token no longer matches any user. Repository and branch
// activity rows are shared and stay.
func (s *Store) RemoveUser(ctx context.Context, name string) (UserData, error) {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return UserData{}, fmt.Errorf("remove user %q: %w", name, err)
	}
	name = normalized
	var data UserData
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var err error
		if data, err = countUserData(ctx, tx, name); err != nil {
			return err
		}
		// Foreign keys cascade from the user to its sessions, rooms and memories, and from those
		// to the messages, deliveries, tags and references. The full-text index of the memories
		// is a virtual table without foreign keys: its rows are deleted first.
		if _, err := tx.ExecContext(ctx, `DELETE FROM memories_fts WHERE rowid IN (
			SELECT m.id FROM memories m JOIN users u ON u.id = m.user_id WHERE u.name = ?)`, name); err != nil {
			return err
		}
		// memory_scope_activity does not reference the user. Delete this user's own user-scope
		// row in this transaction. Repository and branch rows are shared and stay.
		if _, err := tx.ExecContext(ctx,
			"DELETE FROM memory_scope_activity WHERE scope = ? AND scope_id = ?",
			ScopeUser, name); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM users WHERE name = ?", name)
		return err
	})
	if err != nil {
		return UserData{}, fmt.Errorf("remove user %q: %w", name, err)
	}
	return data, nil
}
