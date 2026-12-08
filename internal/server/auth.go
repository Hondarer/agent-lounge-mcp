package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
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
	// msgSourceRejected is the 403 body for a token whose user may not connect from this
	// address. The name and the address are substituted. It names no token.
	msgSourceRejected = "agents-watercooler-mcp rejected the request because user %s is not allowed to connect from %s: " +
		"ask the server administrator to allow this address (agents-watercooler-mcp user allow-from)."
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

// sourceKey is the context key of the address an allow list is checked against (see
// requestSource). attachUser copies it into the token information, which is the only fact
// a tool call receives about the HTTP request.
type sourceKey struct{}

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
//   - a token of a user whose allow list does not contain the source address: 403, after the
//     token has named the user. The user local is never restricted, and a user with no list
//     may connect from anywhere. The rejection is one log line naming the user and the
//     address. The last use of the token is not written: the request was not accepted.
//
// A request with an accepted token also records the last use of the token (see tokenUses).
//
// The token itself does not travel further: the request goes on with a placeholder in its
// Authorization header (see attachUser). The source address does travel, on the context, so
// the tools can see the address this request was accepted from.
func authenticate(cfg config.Config, sess Session, next http.Handler) http.Handler {
	required := cfg.TokenRequired()
	uses := newTokenUses(sess.Store)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// An empty trusted-proxy list ignores X-Forwarded-For. netsrc.Allowed cannot
		// express that, because an empty list allows every address.
		source := requestSource(r, cfg.TrustedProxies)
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
			// local has no token and cannot be given a list. Skipping it by name keeps
			// that rule even if a row were ever stored for it.
			if user.Name != store.LocalUser && !netsrc.Allowed(source, user.AllowedSources) {
				addr := sourceText(source)
				log.Printf("rejected a request: user %s is not allowed to connect from %s", user.Name, addr)
				http.Error(w, fmt.Sprintf(msgSourceRejected, user.Name, addr), http.StatusForbidden)
				return
			}
			uses.record(r.Context(), user.ID)
		}
		ctx := context.WithValue(r.Context(), userKey{}, user)
		ctx = context.WithValue(ctx, tokenHashKey{}, hash)
		ctx = context.WithValue(ctx, sourceKey{}, source)
		r = r.Clone(ctx)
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
		source, _ := ctx.Value(sourceKey{}).(netip.Addr)
		return tools.TokenInfo(user, hash, source), nil
	}
	// The SDK is given no expiry: authenticate checks the expiry of the token on every request,
	// against the database, so that user expiry takes effect without a restart.
	return sdkauth.RequireBearerToken(verify, &sdkauth.RequireBearerTokenOptions{AllowMissingExpiration: true})(next)
}
