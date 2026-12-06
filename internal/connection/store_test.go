package connection

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRegistrationFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "connections") // created with mode 0700
	t.Setenv(EnvDir, dir)
	if _, err := Load("default"); !errors.Is(err, ErrNotRegistered) {
		t.Fatalf("Load without registration: %v", err)
	}
	r := &Registration{Name: "default", URL: "http://127.0.0.1:1/mcp", Token: "secret", Registered: time.Now().UTC()}
	if err := Add(r); err != nil {
		t.Fatal(err)
	}
	if err := Add(&Registration{Name: "default", URL: r.URL}); !errors.Is(err, ErrExists) {
		t.Fatalf("second Add: %v", err)
	}
	// Names that differ in case or script keep files of their own.
	for i, as := range []string{"Alice", "alice", "ありす"} {
		if err := r.SaveParticipant(&Participant{As: as, Key: as + "-key", Name: as, Join: []byte(`{"n":` + string(rune('1'+i)) + `}`)}); err != nil {
			t.Fatal(err)
		}
	}
	ps, err := r.Participants()
	if err != nil || len(ps) != 3 || ps[0].As != "Alice" || ps[1].As != "alice" || ps[2].Key != "ありす-key" {
		t.Fatalf("Participants = %+v, %v", ps, err)
	}
	if p, err := r.Participant("bob"); err != nil || p.Key != "" || p.As != "bob" {
		t.Fatalf("Participant without file = %+v, %v", p, err)
	}

	// A file without the format marker, such as a state file of an earlier version, is no
	// registration.
	old := filepath.Join(dir, registrationsDir, "old")
	if err := os.MkdirAll(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, registrationFile), []byte(`{"name":"old","url":"http://x"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load("old"); err == nil {
		t.Fatal("Load accepted a file without the format marker")
	}
	regs, err := List()
	if err != nil || len(regs) != 1 || regs[0].Name != "default" {
		t.Fatalf("List = %+v, %v", regs, err)
	}

	// The lock of a participant waits for its holder.
	unlock, err := r.LockParticipant(t.Context(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := r.LockParticipant(ctx, "alice"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second lock: %v", err)
	}
	other, err := r.LockParticipant(t.Context(), "Alice")
	if err != nil {
		t.Fatalf("lock of another participant: %v", err)
	}
	other()
	unlock()
	again, err := r.LockParticipant(t.Context(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	again()

	if err := Remove("default"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(r.dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("folder after Remove: %v", err)
	}
}
