package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var columnGap = regexp.MustCompile(` {2,}`)

// untable turns the aligned output of a list command back into tab-separated cells, so that a
// test can compare cells: the spaces before an indented line and every run of two or more
// spaces become one tab. It relies on the cells holding no two spaces in a row and no empty
// value, which the list commands print as "-".
func untable(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		rest := strings.TrimLeft(l, " ")
		prefix := ""
		if rest != l {
			prefix = "\t"
		}
		lines[i] = prefix + columnGap.ReplaceAllString(rest, "\t")
	}
	return strings.Join(lines, "\n")
}

// listed runs a subcommand helper and, for its list command, untables standard output.
func listed(run func(...string) (int, string, string), args ...string) (int, string, string) {
	code, stdout, stderr := run(args...)
	if len(args) > 0 && args[0] == "list" {
		stdout = untable(stdout)
	}
	return code, stdout, stderr
}

// checkAligned fails unless every line of out starts each column where the header starts it:
// the column starts after at least two spaces, and every line has the same columns. Lines
// that start with a space (the recipients of message list --details) are skipped.
func checkAligned(t *testing.T, what, out string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("%s: want a header and rows, got %q", what, out)
	}
	header := lines[0]
	if strings.Contains(out, "\t") {
		t.Fatalf("%s: output has a tab: %q", what, out)
	}
	starts := []int{0}
	for _, m := range columnGap.FindAllStringIndex(header, -1) {
		starts = append(starts, m[1])
	}
	for _, l := range lines[1:] {
		if strings.HasPrefix(l, " ") {
			continue
		}
		got := []int{0}
		for _, m := range columnGap.FindAllStringIndex(l, -1) {
			got = append(got, m[1])
		}
		// The last column (a title, say) is not padded, so its own spaces count only up to
		// the number of columns.
		if len(got) < len(starts) {
			t.Fatalf("%s: line %q has %d columns, the header %d", what, l, len(got), len(starts))
		}
		for i, s := range starts {
			if got[i] != s {
				t.Fatalf("%s: column %d of %q starts at %d, the header's at %d", what, i, l, got[i], s)
			}
		}
	}
}

func TestUntable(t *testing.T) {
	in := "ID  NAME   TITLE\n1   alice  Build fix\n      bob  queued\n"
	want := "ID\tNAME\tTITLE\n1\talice\tBuild fix\n\tbob\tqueued\n"
	if got := untable(in); got != want {
		t.Fatalf("untable = %q, want %q", got, want)
	}
}

// TestListCommandsAlignColumns checks that the four list commands print columns aligned with
// spaces, with values of different widths in a column and "-" for an empty value.
func TestListCommandsAlignColumns(t *testing.T) {
	db := filepath.Join(t.TempDir(), "watercooler.db")
	seed(t, db, time.Now())
	seedMemories(t, db, time.Now())
	for _, name := range []string{"a", "a-much-longer-user-name"} {
		if code, _, _ := user("add", name, "--db", db); code != 0 {
			t.Fatalf("user add %s failed", name)
		}
	}
	if code, _, _ := user("allow-from", "a", "192.0.2.0/24", "--db", db); code != 0 {
		t.Fatal("user allow-from failed")
	}
	for _, c := range []struct {
		what string
		run  func(...string) (int, string, string)
		db   string
	}{
		{"user list", userRaw, db},
		{"session list", sessionRaw, db},
		{"memory list", memoryRaw, db},
		{"message list", messageCmdRaw, seedMessages(t).path},
	} {
		code, stdout, stderr := c.run("list", "--db", c.db)
		if code != 0 || stderr != "" {
			t.Fatalf("%s: %d %q", c.what, code, stderr)
		}
		checkAligned(t, c.what, stdout)
	}
	code, stdout, _ := messageCmdRaw("list", "--details", "--db", seedMessages(t).path)
	if code != 0 || !strings.Contains(stdout, "\n ") {
		t.Fatalf("message list --details: %d %q", code, stdout)
	}
	checkAligned(t, "message list --details", stdout)
	// The recipient lines start where SENT does and are aligned among themselves (the first
	// one stands for the header).
	indent := strings.Index(stdout, "SENT")
	var subs []string
	for _, l := range strings.Split(stdout, "\n") {
		if !strings.HasPrefix(l, " ") {
			continue
		}
		if strings.TrimLeft(l, " ") != l[indent:] {
			t.Fatalf("recipient line %q is not indented to SENT (column %d)", l, indent)
		}
		subs = append(subs, l[indent:])
	}
	checkAligned(t, "recipient lines", strings.Join(subs, "\n")+"\n")
}

func TestTableFlush(t *testing.T) {
	var b strings.Builder
	tw := newTable(&b)
	tw.Write([]byte("ID\tNAME\tTITLE\n10\tab\ta  b\n\tlong-name\tqueued\tT\n\tx\tacked\tT\n1\tabcdef\t-\n"))
	if err := tw.Flush(); err != nil {
		t.Fatal(err)
	}
	want := "ID  NAME    TITLE\n10  ab      a  b\n    long-name  queued  T\n    x          acked   T\n1   abcdef  -\n"
	if b.String() != want {
		t.Fatalf("table = %q, want %q", b.String(), want)
	}
}
