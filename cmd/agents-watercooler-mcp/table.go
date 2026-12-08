package main

import (
	"io"
	"strings"
	"unicode/utf8"
)

// table collects the lines of a list command, cells separated by tabs, and prints them as
// columns aligned with spaces, two or more between columns. A line that starts with a tab is
// a sub-line (the recipients of message list --details): sub-lines are aligned among
// themselves and indented to the second column. The last cell of a line is not padded. An
// empty cell would read as a missing column, so the callers print "-" for an empty value.
// Write the lines, then call Flush.
type table struct {
	w   io.Writer
	buf strings.Builder
}

func newTable(w io.Writer) *table { return &table{w: w} }

func (t *table) Write(p []byte) (int, error) { return t.buf.Write(p) }

// Flush prints the collected lines.
func (t *table) Flush() error {
	text := strings.TrimSuffix(t.buf.String(), "\n")
	t.buf.Reset()
	if text == "" {
		return nil
	}
	type line struct {
		cells []string
		sub   bool
	}
	var lines []line
	var widths, subWidths []int
	grow := func(ws []int, cells []string) []int {
		for i, c := range cells[:len(cells)-1] {
			if i == len(ws) {
				ws = append(ws, 0)
			}
			ws[i] = max(ws[i], utf8.RuneCountInString(c))
		}
		return ws
	}
	for _, l := range strings.Split(text, "\n") {
		sub := strings.HasPrefix(l, "\t")
		cells := strings.Split(strings.TrimPrefix(l, "\t"), "\t")
		if sub {
			subWidths = grow(subWidths, cells)
		} else {
			widths = grow(widths, cells)
		}
		lines = append(lines, line{cells, sub})
	}
	indent := ""
	if len(widths) > 0 {
		indent = strings.Repeat(" ", widths[0]+2)
	}
	var b strings.Builder
	for _, l := range lines {
		ws := widths
		if l.sub {
			ws = subWidths
			b.WriteString(indent)
		}
		for i, c := range l.cells {
			b.WriteString(c)
			if i < len(l.cells)-1 {
				b.WriteString(strings.Repeat(" ", ws[i]-utf8.RuneCountInString(c)+2))
			}
		}
		b.WriteByte('\n')
	}
	_, err := io.WriteString(t.w, b.String())
	return err
}

// orDash returns s, or "-" when s is empty.
func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
