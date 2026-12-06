package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// Bodies of the 401 responses. Each states the cause in one sentence, which an agent can pass on
// to its user. They never quote the token.
const (
	msgTokenMissing = "agents-watercooler-mcp requires a token: register this server in the agent with the header " +
		"Authorization: Bearer <token>, using a token issued by agents-watercooler-mcp user add."
	msgTokenInvalid = "agents-watercooler-mcp rejected the token because it is not valid (it is mistyped, " +
		"or its user was removed or given a new token): ask the user to check the token registered for this server."
	msgTokenExpired = "agents-watercooler-mcp rejected the token because it has expired: ask the server administrator " +
		"to extend it (agents-watercooler-mcp user expiry) or to issue a new one (agents-watercooler-mcp user rotate)."
)

// tokenUseInterval is the shortest time between two writes of the last use of one user's token
// (see tokenUses).
const tokenUseInterval = time.Minute

// tokenUses records the last use of each user's token (store.RecordTokenUse) for the requests
// authenticated with a token. Every request is a candidate, and an agent sends several in a
// second while it works, so writing the database each time would add a write transaction to
// most requests for a value shown in minutes at best (user list). Instead each user's write is
// skipped until tokenUseInterval has passed since the previous one, remembered here in the
// server process. The memory is lost when the server stops; the first request after a start
// writes again. A failed write is logged, and the request goes on.
type tokenUses struct {
	st *store.Store
	mu sync.Mutex
	// last is the time of the last write for each user ID, by the store's clock.
	last map[int64]time.Time
}

func newTokenUses(st *store.Store) *tokenUses {
	return &tokenUses{st: st, last: map[int64]time.Time{}}
}

// record writes the last use of the user's token, unless it was written for the user less than
// tokenUseInterval ago.
func (t *tokenUses) record(ctx context.Context, userID int64) {
	now := t.st.Now()
	t.mu.Lock()
	if prev, ok := t.last[userID]; ok && now.Sub(prev) < tokenUseInterval {
		t.mu.Unlock()
		return
	}
	// Taken before the write, so that concurrent requests of the user do not all write.
	t.last[userID] = now
	t.mu.Unlock()
	if err := t.st.RecordTokenUse(ctx, userID); err != nil {
		log.Printf("record the last use of a token: %v", err)
	}
}

// checkHost limits the Host header of MCP requests. The check stops web pages that make a
// browser send requests to a loopback server under another name (DNS rebinding); cross-origin
// browser requests are rejected separately, in every configuration (see Handler).
//
//   - Listening only on loopback: the loopback names and addresses, and the names given with
//     --allowed-host (for a reverse proxy in front).
//   - Listening on an address other than loopback (--allow-remote): no check. The name that
//     reaches the server depends on the user's network, so no list could be right. Every
//     request needs a token there, and a page in a browser cannot attach one, so the requests
//     the check would stop are rejected by authenticate instead.
func checkHost(cfg config.Config, next http.Handler) http.Handler {
	if cfg.ListensRemote() {
		return next
	}
	allowed := map[string]bool{}
	for _, h := range cfg.AllowedHosts {
		allowed[strings.Trim(config.NormalizeHost(h), "[]")] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(config.NormalizeHost(host), "[]")
		if !config.IsLoopbackHost(host) && !allowed[host] {
			http.Error(w, fmt.Sprintf("Forbidden: invalid Host header %q", r.Host), http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// userKey is the context key of the user authenticate decided for a request.
type userKey struct{}

// tokenHashKey is the context key of the hash of the token the request was authenticated
// with; absent for a request without a token.
type tokenHashKey struct{}

// authenticate decides the user of each MCP request from its Authorization header, looking the
// token up on every request, so that removing a user or rotating its token takes effect at the
// next request:
//
//   - a valid token: its user;
//   - no token, on a server that does not require one (see config.TokenRequired): the user local;
//   - no token, on a server that requires one: 401 with WWW-Authenticate: Bearer;
//   - a token that matches no user, or a header of another form: 401, whether or not a token
//     is required. A wrong token never falls back to local.
//   - a token whose expiry has passed: 401 with its own body, which tells the user how to get
//     it extended or replaced. It never falls back to local either. The expiry is compared
//     with the server's clock on every request, so it takes effect from the first request at
//     or after the expiry, and an extension (user expiry) from the next request. A chat_inbox
//     already waiting inside one request notices it at its check interval (see tools).
//
// A request with a valid token also records the last use of the token (see tokenUses).
//
// The token itself does not travel further: the request goes on with a placeholder in its
// Authorization header (see attachUser).
func authenticate(cfg config.Config, sess Session, next http.Handler) http.Handler {
	required := cfg.TokenRequired()
	uses := newTokenUses(sess.Store)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, present, err := auth.BearerToken(r.Header)
		var user store.User
		var hash string
		switch {
		case err != nil:
			unauthorized(w, `Bearer error="invalid_token"`, msgTokenInvalid)
			return
		case !present && required:
			unauthorized(w, "Bearer", msgTokenMissing)
			return
		case !present:
			user = sess.LocalUser
		case !auth.WellFormed(token):
			unauthorized(w, `Bearer error="invalid_token"`, msgTokenInvalid)
			return
		default:
			hash = auth.Hash(token)
			user, err = sess.Store.UserByTokenHash(r.Context(), hash)
			switch {
			case errors.Is(err, store.ErrNoSuchUser):
				unauthorized(w, `Bearer error="invalid_token"`, msgTokenInvalid)
				return
			case errors.Is(err, store.ErrTokenExpired):
				unauthorized(w, `Bearer error="invalid_token"`, msgTokenExpired)
				return
			case err != nil:
				log.Printf("authenticate a request: %v", err)
				http.Error(w, "agents-watercooler-mcp could not check the token: internal error.", http.StatusInternalServerError)
				return
			}
			uses.record(r.Context(), user.ID)
		}
		r = r.Clone(context.WithValue(context.WithValue(r.Context(), userKey{}, user), tokenHashKey{}, hash))
		r.Header.Set("Authorization", "Bearer "+placeholderToken)
		next.ServeHTTP(w, r)
	})
}

func unauthorized(w http.ResponseWriter, challenge, msg string) {
	w.Header().Set("WWW-Authenticate", challenge)
	http.Error(w, msg, http.StatusUnauthorized)
}

// placeholderToken replaces the token in the requests passed to the SDK, which reads a bearer
// header (see attachUser) but must not see the secret.
const placeholderToken = "authenticated"

// attachUser hands the user decided by authenticate to the SDK as its token information
// (tools.TokenInfo), with which the tools receive the user of every request
// (tools.Deps.RequestUser). The SDK exposes no other way to attach it: its bearer token
// middleware is the one function that stores token information in a request, so attachUser
// uses that middleware with a verifier that returns the decided user and ignores the
// placeholder token.
//
// The handler is stateless (see Handler), so the SDK binds no connection to the user: each
// request is authenticated on its own, and a session key is bound to the user of the request
// that got it (see tools/presence.go).
func attachUser(next http.Handler) http.Handler {
	verify := func(ctx context.Context, _ string, _ *http.Request) (*sdkauth.TokenInfo, error) {
		user, ok := ctx.Value(userKey{}).(store.User)
		if !ok {
			return nil, sdkauth.ErrInvalidToken
		}
		hash, _ := ctx.Value(tokenHashKey{}).(string)
		return tools.TokenInfo(user, hash), nil
	}
	// The SDK is given no expiry: authenticate checks the expiry of the token on every request,
	// against the database, so that user expiry takes effect without a restart.
	return sdkauth.RequireBearerToken(verify, &sdkauth.RequireBearerTokenOptions{AllowMissingExpiration: true})(next)
}
