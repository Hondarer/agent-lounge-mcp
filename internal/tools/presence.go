package tools

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// presence maps session keys to the watercooler sessions they joined.
//
// watercooler_join returns a session key (session_key), and every tool that acts as a session
// takes it as an argument: the key, not the MCP connection, tells the server who calls. The Go
// SDK serves protocol 2026-07-28 only on its stateless HTTP handler, which keeps no state for
// each connection (see server.Handler), so a join cannot be bound to a connection. An agent
// cannot pass a session name to these tools, so it cannot read another session's inbox by
// naming it; a key is a random value of keyBytes bytes that only its joiner was told, and it is
// bound to the user of the request that got it: a key passed by another user is unknown.
//
// The keys live in memory only, not in the database, so the schema does not change. After a
// server restart every key is unknown, and the agent calls watercooler_join again with the same
// name, which continues the session with its unread messages (they are in the database).
//
// One session has at most one live key (its join). A join ends:
//   - when the same user joins with the session's name again without the key: the later join
//     takes the session over, and the old key reports that (ReasonTakenOver);
//   - when the key's holder passes the key to watercooler_join: to another name (switching) or to the
//     same name (a profile update). The old key becomes unknown;
//   - when the session is deleted from the database: the key reports that (ReasonSessionDeleted);
//   - after cfg.ConnectionIdle without a call that passes the key (0: never). A call in
//     progress, such as a waiting chat_inbox, stops the time. The server cannot tell that an
//     agent's CLI ended, so a join stays (and watercooler_who shows the session connected) until
//     then.
type presence struct {
	mu sync.Mutex
	// now is the clock the idle time is measured with.
	now func() time.Time
	// idle is how long a join lasts without calls; 0: forever.
	idle time.Duration
	// joins holds the live joins by key.
	joins map[string]*join
	// bySession holds the live join of each session ID.
	bySession map[int64]*join
	// ended remembers keys whose join ended for a reason the holder must learn: taken over or
	// session deleted. Their next calls say so. They are forgotten on the same idle rule as
	// joins.
	ended map[string]*endedKey
	// joined counts the keys issued, for the diagnostics.
	joined int64
}

// keyBytes is the number of random bytes of a session key (256 bits).
const keyBytes = 32

// userRef identifies a user across removal and re-creation under the same name, which may reuse
// the database ID.
type userRef struct {
	id      int64
	created int64
}

func refOf(u store.User) userRef {
	return userRef{id: u.ID, created: u.CreatedAt.UnixNano()}
}

// join is the live join of a session under one key.
type join struct {
	key    string
	user   userRef
	sess   store.Session
	number int64
	// lastUsed is when the last call with the key started or ended.
	lastUsed time.Time
	// calls is the number of calls with the key in progress.
	calls int
}

// endedKey is a key whose join ended for reason.
type endedKey struct {
	user     userRef
	reason   string
	name     string
	lastUsed time.Time
}

func newPresence(now func() time.Time, idle time.Duration) *presence {
	return &presence{
		now:       now,
		idle:      idle,
		joins:     map[string]*join{},
		bySession: map[int64]*join{},
		ended:     map[string]*endedKey{},
	}
}

// Reason codes. A failed call because of its session key has its code in the _meta of the
// result under ReasonMetaKey. The CLI mode (agents-watercooler-mcp call) decides from the code, not
// from the error text, whether to join again by itself: it does for ReasonKeyUnknown only.
const (
	// ReasonMetaKey is the key of the reason code in the _meta of a tool result.
	ReasonMetaKey = "agents-watercooler-mcp/reason"
	// ReasonKeyMissing: the call passed no session_key.
	ReasonKeyMissing = "key_missing"
	// ReasonKeyUnknown: the key is not a live key of the user (its join ended after the idle
	// time, the server restarted, it belongs to another user, or it is wrong).
	ReasonKeyUnknown = "key_unknown"
	// ReasonTakenOver: a later watercooler_join of the user with the same name took the session over.
	ReasonTakenOver = "taken_over"
	// ReasonSessionDeleted: the session was deleted from the database.
	ReasonSessionDeleted = "session_deleted"
)

// keyError is the error of a call that failed because of its session key.
type keyError struct {
	reason string
	msg    string
}

func (e *keyError) Error() string { return e.msg }

// reasonOf returns the reason code of err, or "".
func reasonOf(err error) string {
	var ke *keyError
	if errors.As(err, &ke) {
		return ke.reason
	}
	return ""
}

var errKeyMissing = &keyError{reason: ReasonKeyMissing, msg: "session_key is missing: call " + toolJoin + " first, " +
	"keep the session_key of its result, and pass it as session_key to every later call (all tools except " + toolHelp + ", " + toolInfo + " and the admin_user tools). " +
	"Pass the name used before to " + toolJoin + " to continue that session and receive its unread messages. " +
	"Call " + toolHelp + " for the usage guide"}

var errKeyUnknown = &keyError{reason: ReasonKeyUnknown, msg: "session_key is not valid: the join ended (it was not used for a while, or the server was restarted), " +
	"or the value is wrong. Call " + toolJoin + " again with your session name to continue that session and its unread messages, " +
	"and pass the new session_key to every later call. Call " + toolHelp + " for the usage guide"}

func takenOverError(name string) error {
	return &keyError{reason: ReasonTakenOver, msg: fmt.Sprintf("not joined: a later %s of your user with the name %q took the session over, "+
		"and this session_key no longer works. Call %s again: with a different name to keep both, or with %q to take it back, "+
		"and pass the new session_key to every later call. Call %s for the usage guide", toolJoin, name, toolJoin, name, toolHelp)}
}

// sessionDeletedError tells a caller that its session was deleted and how to go on.
func sessionDeletedError(name string) error {
	return &keyError{reason: ReasonSessionDeleted, msg: fmt.Sprintf("your session %q was deleted (it was not used for a long time, or an administrator removed it), "+
		"together with its unread messages and the messages it sent. Call %s again: joining with the name %q creates a new session; "+
		"pass its session_key to every later call. Call %s for the usage guide", name, toolJoin, name, toolHelp)}
}

// newKey returns a new session key from the cryptographic random source.
func newKey() string {
	b := make([]byte, keyBytes)
	rand.Read(b) // never returns an error (crypto/rand)
	return base64.RawURLEncoding.EncodeToString(b)
}

// expired reports whether a join (or ended key) last used at lastUsed, with calls in progress,
// is over at now. p.mu is held.
func (p *presence) expired(lastUsed time.Time, calls int, now time.Time) bool {
	return p.idle > 0 && calls == 0 && now.Sub(lastUsed) >= p.idle
}

// pruneLocked forgets the joins and ended keys whose idle time has passed. p.mu is held.
func (p *presence) pruneLocked(now time.Time) {
	if p.idle == 0 {
		return
	}
	for k, j := range p.joins {
		if p.expired(j.lastUsed, j.calls, now) {
			p.removeLocked(j)
			delete(p.joins, k)
		}
	}
	for k, e := range p.ended {
		if p.expired(e.lastUsed, 0, now) {
			delete(p.ended, k)
		}
	}
}

// removeLocked drops j from bySession. p.mu is held.
func (p *presence) removeLocked(j *join) {
	if p.bySession[j.sess.ID] == j {
		delete(p.bySession, j.sess.ID)
	}
}

// acquire returns the live join of key for user and counts a call in progress on it, which
// stops its idle time until release. It fails with errKeyMissing, errKeyUnknown or the error
// of an ended key.
func (p *presence) acquire(user store.User, key string) (*join, error) {
	if key == "" {
		return nil, errKeyMissing
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	p.pruneLocked(now)
	ref := refOf(user)
	if j, ok := p.joins[key]; ok && j.user == ref {
		j.calls++
		j.lastUsed = now
		return j, nil
	}
	if e, ok := p.ended[key]; ok && e.user == ref {
		e.lastUsed = now
		return nil, e.err()
	}
	return nil, errKeyUnknown
}

// release ends a call counted by acquire.
func (p *presence) release(j *join) {
	p.mu.Lock()
	defer p.mu.Unlock()
	j.calls--
	j.lastUsed = p.now()
}

func (e *endedKey) err() error {
	if e.reason == ReasonTakenOver {
		return takenOverError(e.name)
	}
	return sessionDeletedError(e.name)
}

// check reports what became of j, a join acquired by a call in progress: nil while it is live,
// the error of its key when it was taken over or its session deleted, and errJoinEnded when it
// ended otherwise (switched to another name, or replaced by a profile update).
func (p *presence) check(j *join) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.joins[j.key] == j {
		return nil
	}
	if e, ok := p.ended[j.key]; ok {
		return e.err()
	}
	return errJoinEnded
}

// errJoinEnded is returned by check for a join its own holder ended.
var errJoinEnded = errors.New("join ended")

// bind joins user as sess with a new key and returns the join. oldKey is the session_key passed
// to watercooler_join, if any: when it is a live key of user, its join ends (switching to another
// name, or a profile update under the same one) and the key becomes unknown. Another key's
// live join of sess ends as taken over. A key of oldKey that is not live is ignored: the
// agent joins as it would without one.
//
// bind returns the IDs of the sessions whose join changed. chat_inbox calls waiting for these
// sessions must be woken, so that a call whose join ended stops waiting.
func (p *presence) bind(user store.User, oldKey string, sess store.Session) (j *join, changed []int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	p.pruneLocked(now)
	ref := refOf(user)
	if cur, ok := p.joins[oldKey]; ok && oldKey != "" && cur.user == ref {
		delete(p.joins, oldKey)
		p.removeLocked(cur)
		changed = append(changed, cur.sess.ID)
	}
	if prev, ok := p.bySession[sess.ID]; ok {
		delete(p.joins, prev.key)
		delete(p.bySession, sess.ID)
		p.ended[prev.key] = &endedKey{user: prev.user, reason: ReasonTakenOver, name: sess.Name, lastUsed: now}
		changed = append(changed, sess.ID)
	}
	p.joined++
	j = &join{key: newKey(), user: ref, sess: sess, number: p.joined, lastUsed: now}
	p.joins[j.key] = j
	p.bySession[sess.ID] = j
	return j, changed
}

// dropDeleted ends j, whose session no longer exists in the database, so that the key's calls
// say the session was deleted.
func (p *presence) dropDeleted(j *join) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.joins[j.key] != j {
		return // ended meanwhile
	}
	delete(p.joins, j.key)
	p.removeLocked(j)
	p.ended[j.key] = &endedKey{user: j.user, reason: ReasonSessionDeleted, name: j.sess.Name, lastUsed: p.now()}
}

// connected reports whether the session has a live join.
func (p *presence) connected(sessionID int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	j, ok := p.bySession[sessionID]
	return ok && !p.expired(j.lastUsed, j.calls, p.now())
}

// live reports whether any join is live.
func (p *presence) live() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	for _, j := range p.joins {
		if !p.expired(j.lastUsed, j.calls, now) {
			return true
		}
	}
	return false
}
