package tools

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// Administration tools. They are listed for every caller (the tool list does not depend on
// the user) and rejected, when called, unless the caller is an administrator. They take no
// session key: managing users is not acting as a session. The user local is always a member,
// rejected by name even when its row says otherwise, and cannot be a target; the store
// rejects that name.
const (
	toolUserList   = "admin_user_list"
	toolUserExpiry = "admin_user_expiry"
	toolUserRemove = "admin_user_remove"
	toolUserAllow  = "admin_user_allow_from"
)

// AdminTools returns the names of the administration tools, in registration order.
// The keyless set, the CLI and the test client decide from this list that the tools take no
// session key. The Python harness keeps its own copy.
func AdminTools() []string {
	return []string{toolUserList, toolUserExpiry, toolUserRemove, toolUserAllow}
}

func registerAdmin(r *Registry, d *Deps) {
	add(r, groupAdmin, &mcp.Tool{
		Name:  toolUserList,
		Title: "List users",
		Description: "List the users of this server. Each has name, role (member or admin), created_at, sessions, " +
			"last_used_at, token_expires_at and allow_from (canonical addresses or networks; empty when the user may connect from anywhere). " +
			"It returns no token. A role is changed by a server command, not by a tool. The user local is always a member. " +
			"Only an administrator can call it. It needs no watercooler_join and no session_key. " +
			"Anyone else gets an error.",
		Annotations: readOnly(),
	}, d.adminUserList)

	add(r, groupAdmin, &mcp.Tool{
		Name:  toolUserExpiry,
		Title: "Change a token expiry",
		Description: "Change the expiry of a user's token. Pass name and one of expires_in or never. " +
			"expires_in is a duration from now, at least 1s, such as 90d, 1d12h or 36h (d is 24 hours). " +
			"never: true means the token does not expire. Pass only one of them. The token itself stays the same. " +
			"The user local cannot be the target. Only an administrator can call it. It needs no watercooler_join and no session_key.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: false, OpenWorldHint: new(false)},
	}, d.adminUserExpiry)

	add(r, groupAdmin, &mcp.Tool{
		Name:  toolUserRemove,
		Title: "Remove a user",
		Description: "Delete a user, or preview that deletion. confirm false (the default) returns how many sessions, messages, " +
			"deliveries and memories would be deleted and deletes nothing. confirm true deletes the user and returns those counts. " +
			"The user local cannot be the target. An administrator can remove their own user; later requests with that token are rejected. " +
			"Only an administrator can call it. It needs no watercooler_join and no session_key.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: false, OpenWorldHint: new(false)},
	}, d.adminUserRemove)

	add(r, groupAdmin, &mcp.Tool{
		Name:  toolUserAllow,
		Title: "Set allowed addresses",
		Description: "Replace the addresses a user's token may connect from. Pass name and one of allow_from or any. " +
			"allow_from holds IPv4 or IPv6 addresses or CIDR networks; they are stored in canonical form and duplicates are dropped. More than 64 is an error. " +
			"any: true clears the list, so the token may connect from anywhere. Pass only one of them. " +
			"The user local cannot be the target. An administrator can change their own list. " +
			"Only an administrator can call it. It needs no watercooler_join and no session_key.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: false, OpenWorldHint: new(false)},
	}, d.adminUserAllow)
}

// requireAdmin rejects a caller who is not an administrator. The role is the one authenticate
// attached to this request. The user local is rejected by name as well as by role: a row that
// says admin must not make a connection without a token an administrator.
func (d *Deps) requireAdmin(req *mcp.CallToolRequest, tool string) error {
	u := d.RequestUser(req)
	if u.Name == store.LocalUser || u.Role != store.RoleAdmin {
		return fmt.Errorf("only an administrator can use %s: ask the server administrator.", tool)
	}
	return nil
}

// UserListInput defines arguments for admin_user_list.
type UserListInput struct{}

// ListedUser is one user in the result of admin_user_list.
type ListedUser struct {
	Name           string   `json:"name" jsonschema:"user name"`
	Role           string   `json:"role" jsonschema:"member or admin"`
	CreatedAt      string   `json:"created_at" jsonschema:"time the user was created (RFC 3339, UTC)"`
	Sessions       int      `json:"sessions" jsonschema:"number of sessions of the user"`
	LastUsedAt     string   `json:"last_used_at,omitempty" jsonschema:"later of the last request with the user's token and the last activity of its sessions (RFC 3339, UTC); absent when neither has happened"`
	TokenExpiresAt string   `json:"token_expires_at,omitempty" jsonschema:"expiry of the user's token (RFC 3339, UTC); absent when the token does not expire"`
	AllowFrom      []string `json:"allow_from" jsonschema:"canonical addresses or networks the token may connect from; empty when it may connect from anywhere"`
}

// UserListOutput is the result of admin_user_list.
type UserListOutput struct {
	Users []ListedUser `json:"users" jsonschema:"every user, in name order"`
}

func (d *Deps) adminUserList(ctx context.Context, req *mcp.CallToolRequest, _ UserListInput) (*mcp.CallToolResult, UserListOutput, error) {
	if err := d.requireAdmin(req, toolUserList); err != nil {
		return nil, UserListOutput{}, err
	}
	users, err := d.Store.ListUsers(ctx)
	if err != nil {
		return nil, UserListOutput{}, err
	}
	out := UserListOutput{Users: make([]ListedUser, 0, len(users))}
	for _, u := range users {
		item := ListedUser{
			Name:      u.Name,
			Role:      u.Role,
			CreatedAt: formatTime(u.CreatedAt),
			Sessions:  u.Sessions,
			AllowFrom: prefixTexts(u.AllowedSources),
		}
		if !u.LastUsedAt.IsZero() {
			item.LastUsedAt = formatTime(u.LastUsedAt)
		}
		if !u.TokenExpiresAt.IsZero() {
			item.TokenExpiresAt = formatTime(u.TokenExpiresAt)
		}
		out.Users = append(out.Users, item)
	}
	return nil, out, nil
}

// ExpiryInput defines arguments for admin_user_expiry.
type ExpiryInput struct {
	Name      string `json:"name" jsonschema:"user whose token expiry changes"`
	ExpiresIn string `json:"expires_in,omitempty" jsonschema:"duration from now until the token expires, at least 1s, such as 90d, 1d12h or 36h (d is 24 hours). Pass this or never, not both"`
	Never     bool   `json:"never,omitempty" jsonschema:"true: the token does not expire. Pass this or expires_in, not both"`
}

// ExpiryOutput is the result of admin_user_expiry.
type ExpiryOutput struct {
	Name    string `json:"name" jsonschema:"user whose token expiry changed"`
	Expires string `json:"expires" jsonschema:"the new expiry (RFC 3339, UTC), or never when the token does not expire"`
}

func (d *Deps) adminUserExpiry(ctx context.Context, req *mcp.CallToolRequest, in ExpiryInput) (*mcp.CallToolResult, ExpiryOutput, error) {
	if err := d.requireAdmin(req, toolUserExpiry); err != nil {
		return nil, ExpiryOutput{}, err
	}
	if err := oneOf(in.ExpiresIn != "", in.Never, toolUserExpiry, "expires_in", "never"); err != nil {
		return nil, ExpiryOutput{}, err
	}
	name, err := store.NormalizeManagedUser(in.Name)
	if err != nil {
		return nil, ExpiryOutput{}, err
	}
	expiresAt := time.Time{}
	if in.ExpiresIn != "" {
		expiresAt, err = expiryFromNow(d.Store.Now(), in.ExpiresIn)
		if err != nil {
			return nil, ExpiryOutput{}, err
		}
	}
	if err := d.Store.SetTokenExpiry(ctx, name, expiresAt); err != nil {
		return nil, ExpiryOutput{}, err
	}
	text := "never"
	if !expiresAt.IsZero() {
		text = formatTime(expiresAt)
	}
	return nil, ExpiryOutput{Name: name, Expires: text}, nil
}

// expiryFromNow parses a duration the way user expiry --in and user add --expires-in do:
// config.ParseDuration, then at least one second, counted from now.
func expiryFromNow(now time.Time, in string) (time.Time, error) {
	in = strings.TrimSpace(in)
	d, err := config.ParseDuration(in)
	if err != nil {
		return time.Time{}, err
	}
	// The expiry is stored in milliseconds: a shorter duration would make a token that is
	// expired when it is set.
	if d < time.Second {
		return time.Time{}, fmt.Errorf("invalid duration %q: must be at least 1s", in)
	}
	return now.Add(d), nil
}

// RemoveInput defines arguments for admin_user_remove.
type RemoveInput struct {
	Name    string `json:"name" jsonschema:"user to remove"`
	Confirm bool   `json:"confirm,omitempty" jsonschema:"false (the default): report the counts that would be deleted and delete nothing. true: delete the user and return the counts"`
}

// RemoveOutput is the result of admin_user_remove.
type RemoveOutput struct {
	Name       string `json:"name" jsonschema:"user named in the call"`
	Removed    bool   `json:"removed" jsonschema:"true when the user was deleted; false when nothing was deleted"`
	Sessions   int    `json:"sessions" jsonschema:"sessions deleted, or that would be deleted"`
	Messages   int    `json:"messages" jsonschema:"messages deleted, or that would be deleted"`
	Deliveries int    `json:"deliveries" jsonschema:"deliveries deleted, or that would be deleted"`
	Memories   int    `json:"memories" jsonschema:"memories of the user's own scope deleted, or that would be deleted"`
}

func (d *Deps) adminUserRemove(ctx context.Context, req *mcp.CallToolRequest, in RemoveInput) (*mcp.CallToolResult, RemoveOutput, error) {
	if err := d.requireAdmin(req, toolUserRemove); err != nil {
		return nil, RemoveOutput{}, err
	}
	name, err := store.NormalizeManagedUser(in.Name)
	if err != nil {
		return nil, RemoveOutput{}, err
	}
	var data store.UserData
	if in.Confirm {
		data, err = d.Store.RemoveUser(ctx, name)
	} else {
		data, err = d.Store.CountUserData(ctx, name)
	}
	if err != nil {
		return nil, RemoveOutput{}, err
	}
	return nil, RemoveOutput{
		Name: name, Removed: in.Confirm,
		Sessions: data.Sessions, Messages: data.Messages, Deliveries: data.Deliveries, Memories: data.Memories,
	}, nil
}

// AllowInput defines arguments for admin_user_allow_from.
type AllowInput struct {
	Name      string   `json:"name" jsonschema:"user whose allowed addresses are replaced"`
	AllowFrom []string `json:"allow_from,omitempty" jsonschema:"addresses or CIDR networks that replace the allow list. Pass this or any, not both"`
	Any       bool     `json:"any,omitempty" jsonschema:"true: the user may connect from anywhere. Pass this or allow_from, not both"`
}

// AllowOutput is the result of admin_user_allow_from.
type AllowOutput struct {
	Name      string   `json:"name" jsonschema:"user whose allowed addresses changed"`
	AllowFrom []string `json:"allow_from" jsonschema:"canonical addresses or networks the token may now connect from; empty when it may connect from anywhere"`
}

func (d *Deps) adminUserAllow(ctx context.Context, req *mcp.CallToolRequest, in AllowInput) (*mcp.CallToolResult, AllowOutput, error) {
	if err := d.requireAdmin(req, toolUserAllow); err != nil {
		return nil, AllowOutput{}, err
	}
	// An empty allow_from is not a list: clearing the restriction is any: true.
	if err := oneOf(len(in.AllowFrom) > 0, in.Any, toolUserAllow, "allow_from", "any"); err != nil {
		return nil, AllowOutput{}, err
	}
	name, err := store.NormalizeManagedUser(in.Name)
	if err != nil {
		return nil, AllowOutput{}, err
	}
	var sources []string
	if !in.Any {
		sources = in.AllowFrom
	}
	prefixes, err := d.Store.SetAllowedSources(ctx, name, sources)
	if err != nil {
		return nil, AllowOutput{}, err
	}
	return nil, AllowOutput{Name: name, AllowFrom: prefixTexts(prefixes)}, nil
}

// oneOf reports that the caller passed both of a and b, or neither.
func oneOf(a, b bool, tool, nameA, nameB string) error {
	if a == b {
		return fmt.Errorf("%s takes one of %s and %s", tool, nameA, nameB)
	}
	return nil
}

// prefixTexts renders canonical prefixes as text, in the order the store returned. An empty
// list is an empty slice, so the JSON result is [] and not null.
func prefixTexts(prefixes []netip.Prefix) []string {
	out := make([]string, len(prefixes))
	for i, p := range prefixes {
		out[i] = p.String()
	}
	return out
}
