// Package connection keeps the servers registered for the CLI mode (agents-watercooler-mcp tools and
// call, for agents that cannot use MCP) and sends their MCP requests.
//
// There is no background process: every command reads the registration, sends its requests
// straight to the server over Streamable HTTP and exits. What has to outlive one command is
// kept in files in a folder only the current user can use:
//
//	<dir>/registrations/NAME/registration.json      URL, token and time of registration
//	<dir>/registrations/NAME/p-<hex>.json           one participant (--as): its session key,
//	                                                and the arguments and name of its last
//	                                                successful watercooler_join
//	<dir>/registrations/NAME/p-<hex>.lock           lock of that participant
//
// <hex> is the participant name in hexadecimal UTF-8, so that names differing only in case stay
// apart on file systems that ignore case. The files of the background process of earlier
// versions (NAME.sock, NAME.json, NAME.log, NAME.lock directly in <dir>) are neither read nor
// touched, and every file written here carries a format marker that those files lack.
//
// The token and the session keys are written to these files only: never to any output.
package connection

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/ownerdir"
)

// EnvName selects the registration when --connection is not given.
const EnvName = "AGENTS_WATERCOOLER_CONNECTION"

// EnvDir replaces the default folder of the registrations.
const EnvDir = "AGENTS_WATERCOOLER_CONNECTION_DIR"

const (
	registrationFormat = "agents-watercooler-mcp registration 1"
	participantFormat  = "agents-watercooler-mcp participant 1"
	registrationFile   = "registration.json"
	registrationsDir   = "registrations"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// ErrNotRegistered is returned for a registration name that has no registration.
var ErrNotRegistered = errors.New("not registered")

// ErrExists is returned when adding a registration whose name is taken.
var ErrExists = errors.New("already registered")

// Name returns the registration name to use when none is given: AGENTS_WATERCOOLER_CONNECTION, or
// "default".
func Name() string {
	if name := os.Getenv(EnvName); name != "" {
		return name
	}
	return "default"
}

// CheckName reports whether name is a valid registration name.
func CheckName(name string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid connection name %q: use 1 to 32 letters, digits, '.', '_' or '-'", name)
	}
	return nil
}

func directory() (string, error) {
	if dir := os.Getenv(EnvDir); dir != "" {
		absolute, err := filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		return absolute, ownerdir.Ensure(absolute)
	}
	return defaultDir()
}

// registrationsRoot returns <dir>/registrations, created for the current user only.
func registrationsRoot() (string, error) {
	dir, err := directory()
	if err != nil {
		return "", err
	}
	root := filepath.Join(dir, registrationsDir)
	return root, ownerdir.Ensure(root)
}

// Registration is one registered server.
type Registration struct {
	Format     string    `json:"format"`
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	Token      string    `json:"token,omitempty"`
	Registered time.Time `json:"registered"`

	dir string
}

// Participant is what the CLI keeps for one participant name (--as) of a registration.
type Participant struct {
	Format string `json:"format"`
	// As is the participant name.
	As string `json:"as"`
	// Key is the session key of the participant's join, or "".
	Key string `json:"session_key,omitempty"`
	// Name is the session name of the last successful watercooler_join.
	Name string `json:"name,omitempty"`
	// Join holds the arguments of the last successful watercooler_join, without session_key: the
	// CLI joins again with them when the server no longer knows the key.
	Join json.RawMessage `json:"join,omitempty"`
	// Joined is the time of the last successful watercooler_join.
	Joined time.Time `json:"joined,omitzero"`
}

// Load returns the registration called name, or an error wrapping ErrNotRegistered.
func Load(name string) (*Registration, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	root, err := registrationsRoot()
	if err != nil {
		return nil, err
	}
	return load(filepath.Join(root, name), name)
}

func load(dir, name string) (*Registration, error) {
	b, err := os.ReadFile(filepath.Join(dir, registrationFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("connection %q is %w", name, ErrNotRegistered)
	}
	if err != nil {
		return nil, err
	}
	var r Registration
	if json.Unmarshal(b, &r) != nil || r.Format != registrationFormat || r.Name != name {
		return nil, fmt.Errorf("connection %q: %s is not a registration file; remove the connection and add it again", name, filepath.Join(dir, registrationFile))
	}
	r.dir = dir
	return &r, nil
}

// Add saves a new registration. It fails with an error wrapping ErrExists when the name is
// taken.
func Add(r *Registration) error {
	if err := CheckName(r.Name); err != nil {
		return err
	}
	if exists, err := Exists(r.Name); err != nil || exists {
		if err == nil {
			err = fmt.Errorf("connection %q is %w; remove it first with agents-watercooler-mcp connection remove --name %s", r.Name, ErrExists, r.Name)
		}
		return err
	}
	root, err := registrationsRoot()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, r.Name)
	if err := ownerdir.Ensure(dir); err != nil {
		return err
	}
	r.Format, r.dir = registrationFormat, dir
	return writeJSON(filepath.Join(dir, registrationFile), r)
}

// Exists reports whether a registration called name exists.
func Exists(name string) (bool, error) {
	if err := CheckName(name); err != nil {
		return false, err
	}
	root, err := registrationsRoot()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(filepath.Join(root, name, registrationFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// Remove deletes the registration called name with the files of its participants.
func Remove(name string) error {
	r, err := Load(name)
	if err != nil {
		return err
	}
	// Remove the registration file first: a half-removed folder is no registration.
	if err := os.Remove(filepath.Join(r.dir, registrationFile)); err != nil {
		return err
	}
	return os.RemoveAll(r.dir)
}

// List returns all registrations, sorted by name. Folders that hold no valid registration are
// skipped.
func List() ([]*Registration, error) {
	root, err := registrationsRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []*Registration
	for _, e := range entries {
		if !e.IsDir() || CheckName(e.Name()) != nil {
			continue
		}
		if r, err := load(filepath.Join(root, e.Name()), e.Name()); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (r *Registration) participantPath(as, ext string) string {
	return filepath.Join(r.dir, "p-"+hex.EncodeToString([]byte(as))+ext)
}

// Participant returns what is saved for the participant as; a participant with nothing saved
// has an empty Key and Join.
func (r *Registration) Participant(as string) (*Participant, error) {
	b, err := os.ReadFile(r.participantPath(as, ".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return &Participant{As: as}, nil
	}
	if err != nil {
		return nil, err
	}
	var p Participant
	if json.Unmarshal(b, &p) != nil || p.Format != participantFormat || p.As != as {
		return nil, fmt.Errorf("the file of participant %q of connection %q is damaged; remove the connection and add it again", as, r.Name)
	}
	return &p, nil
}

// SaveParticipant writes p, replacing the earlier file at once.
func (r *Registration) SaveParticipant(p *Participant) error {
	p.Format = participantFormat
	return writeJSON(r.participantPath(p.As, ".json"), p)
}

// Participants returns the saved participants, sorted by name.
func (r *Registration) Participants() ([]*Participant, error) {
	matches, err := filepath.Glob(filepath.Join(r.dir, "p-*.json"))
	if err != nil {
		return nil, err
	}
	var out []*Participant
	for _, m := range matches {
		raw, ok := cutAffixes(filepath.Base(m), "p-", ".json")
		as, err := hex.DecodeString(raw)
		if !ok || err != nil {
			continue
		}
		if p, err := r.Participant(string(as)); err == nil {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b *Participant) int {
		switch {
		case a.As < b.As:
			return -1
		case a.As > b.As:
			return 1
		}
		return 0
	})
	return out, nil
}

func cutAffixes(s, prefix, suffix string) (string, bool) {
	if len(s) < len(prefix)+len(suffix) || s[:len(prefix)] != prefix || s[len(s)-len(suffix):] != suffix {
		return "", false
	}
	return s[len(prefix) : len(s)-len(suffix)], true
}

// LockParticipant takes the lock of the participant as, waiting until it is free or ctx ends.
// The calls of one participant hold it while they join, so that concurrent calls that find
// the key unknown join again only once. The returned function releases it.
func (r *Registration) LockParticipant(ctx context.Context, as string) (func(), error) {
	f, err := os.OpenFile(r.participantPath(as, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		if tryLock(f) == nil {
			return func() { _ = f.Close() }, nil // closing the file releases the lock
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}

// writeJSON writes value to path through a temporary file in the same folder and a rename, so
// that a reader sees the old or the new content, never a part. The file is readable and
// writable by the current user only.
func writeJSON(path string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // a no-op after the rename
	// CreateTemp creates the file with mode 0600 already; on Windows the folder's owner-only
	// DACL applies to it.
	_, err = f.Write(append(b, '\n'))
	if err == nil {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	// On Windows the rename fails while another process has the target open to read it, which
	// lasts a moment only: try again for a short while.
	for attempt := 0; ; attempt++ {
		err = os.Rename(tmp, path)
		if err == nil || attempt == 50 {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}
