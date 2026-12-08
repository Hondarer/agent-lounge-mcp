package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/netip"

	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
)

// sourceQueryer is implemented by *sql.DB and *sql.Tx.
type sourceQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// SetAllowedSources replaces the addresses the user's token may connect from. sources are
// canonicalized (see package netsrc) before they are stored; the stored text is that form,
// and the returned prefixes are the same list. An empty sources clears the list, which means
// the token may be used from any address. The user local is rejected: it has no token.
func (s *Store) SetAllowedSources(ctx context.Context, name string, sources []string) ([]netip.Prefix, error) {
	normalized, err := NormalizeManagedUser(name)
	if err != nil {
		return nil, fmt.Errorf("set the allowed sources of %q: %w", name, err)
	}
	prefixes, err := netsrc.Normalize(sources)
	if err != nil {
		return nil, fmt.Errorf("set the allowed sources of %q: %w", normalized, err)
	}
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE name = ?", normalized).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNoSuchUser
		case err != nil:
			return err
		}
		// Replace the whole set in one transaction, so a failure leaves the previous list.
		if _, err := tx.ExecContext(ctx, "DELETE FROM user_allowed_sources WHERE user_id = ?", id); err != nil {
			return err
		}
		for _, p := range prefixes {
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO user_allowed_sources (user_id, prefix) VALUES (?, ?)", id, p.String()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("set the allowed sources of %q: %w", normalized, err)
	}
	return prefixes, nil
}

// loadAllowedSources returns the canonical prefixes stored for one user, in lexicographic
// order. An empty slice means the user may connect from anywhere.
func loadAllowedSources(ctx context.Context, q sourceQueryer, userID int64) ([]netip.Prefix, error) {
	rows, err := q.QueryContext(ctx,
		"SELECT prefix FROM user_allowed_sources WHERE user_id = ? ORDER BY prefix", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []netip.Prefix
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		p, err := netip.ParsePrefix(text)
		if err != nil {
			return nil, fmt.Errorf("stored source %q: %w", text, err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// loadAllAllowedSources returns every user's prefixes, keyed by user id. Users with no rows
// are absent; an absent entry means no restriction.
func loadAllAllowedSources(ctx context.Context, q sourceQueryer) (map[int64][]netip.Prefix, error) {
	rows, err := q.QueryContext(ctx, "SELECT user_id, prefix FROM user_allowed_sources ORDER BY user_id, prefix")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]netip.Prefix{}
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		p, err := netip.ParsePrefix(text)
		if err != nil {
			return nil, fmt.Errorf("stored source %q: %w", text, err)
		}
		out[id] = append(out[id], p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
