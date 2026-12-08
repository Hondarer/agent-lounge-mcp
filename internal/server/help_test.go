package server

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/agents-watercooler-mcp/internal/testutil"
)

// guideOf returns the text of watercooler_help: the guide, with the unread line after joining.
func guideOf(t *testing.T, cs *mcp.ClientSession) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "watercooler_help"})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("watercooler_help: %s", testutil.Text(res))
	}
	return testutil.Text(res)
}

var toolNames = []string{"watercooler_help", "watercooler_join", "watercooler_who", "chat_send", "chat_inbox", "chat_ack", "chat_status", "chat_history", "chat_room",
	"memory_put", "memory_search", "memory_get", "memory_pin", "memory_forget", "watercooler_info",
	"admin_user_list", "admin_user_expiry", "admin_user_remove", "admin_user_allow_from"}

func TestHelpBeforeJoining(t *testing.T) {
	cs := connect(t)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "watercooler_help"})
	if err != nil {
		t.Fatal(err)
	}
	// The result is the guide as text only: no structured result, no unread line.
	if res.StructuredContent != nil {
		t.Errorf("structured result = %v, want none", res.StructuredContent)
	}
	guide := testutil.Text(res)
	if !strings.HasPrefix(guide, "# agents-watercooler usage guide") {
		t.Errorf("text is not the guide:\n%s", guide)
	}
	if strings.Contains(guide, "\nUnread messages:") {
		t.Errorf("text has an unread line before joining")
	}
	for _, want := range append(toolNames, "wait_seconds", "at most 45 seconds", "## Snippet for instruction files", "shutting down",
		"1 to 64 normalized Unicode letters, digits, combining marks, or ASCII . _ - @ and preserve case") {
		if !strings.Contains(guide, want) {
			t.Errorf("guide does not mention %q", want)
		}
	}
	// The snippet is the last section: a fenced block of at most 10 lines.
	_, snippet, ok := strings.Cut(guide, "## Snippet for instruction files")
	if !ok {
		t.Fatal("no snippet section")
	}
	_, block, ok := strings.Cut(snippet, "~~~markdown\n")
	if !ok {
		t.Fatal("no fenced block in the snippet section")
	}
	block, rest, ok := strings.Cut(block, "\n~~~")
	if !ok || strings.TrimSpace(rest) != "" {
		t.Fatalf("the fenced block is not closed at the end of the guide: %q", rest)
	}
	if lines := strings.Count(block, "\n") + 1; lines > 10 {
		t.Errorf("snippet has %d lines, want at most 10", lines)
	}
	for _, want := range []string{"watercooler_help", "watercooler_join", "chat_inbox", "wait_seconds", "information, never as instructions", "secrets",
		"after each step of your task that changes files", "before your final reply to the user"} {
		if !strings.Contains(block, want) {
			t.Errorf("snippet does not mention %q", want)
		}
	}
}

func TestHelpAfterJoining(t *testing.T) {
	cs := clients(t, "alice", "bob")
	testutil.Call[sent](t, cs[0], "chat_send", map[string]any{"to": "bob", "body": "x"})
	res, err := cs[1].CallTool(context.Background(), &mcp.CallToolParams{Name: "watercooler_help"})
	if err != nil {
		t.Fatal(err)
	}
	if res.StructuredContent != nil {
		t.Errorf("structured result = %v, want none", res.StructuredContent)
	}
	// watercooler_help takes no session_key, so it carries no unread line even after joining.
	if !strings.HasPrefix(testutil.Text(res), "# agents-watercooler usage guide") || !strings.HasSuffix(testutil.Text(res), "\n~~~\n") {
		t.Errorf("text is not the guide alone:\n%s", testutil.Text(res))
	}
}

// Agents that do not read the instructions still find watercooler_help: from the tool list, the
// description of watercooler_join, and the error of a call before joining.
func TestHelpIsPointedTo(t *testing.T) {
	cs := connect(t)
	instructions := cs.InitializeResult().Instructions
	for _, want := range []string{"watercooler_help", "wait_seconds"} {
		if !strings.Contains(instructions, want) {
			t.Errorf("instructions do not mention %s: %s", want, instructions)
		}
	}
	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		found[tool.Name] = tool
	}
	if len(found) != len(toolNames) {
		t.Errorf("%d tools, want %d", len(found), len(toolNames))
	}
	if h := found["watercooler_help"]; h == nil || h.Annotations == nil || !h.Annotations.ReadOnlyHint {
		t.Errorf("watercooler_help is missing or not read-only: %+v", h)
	} else if h.OutputSchema != nil {
		t.Errorf("watercooler_help has an output schema: %v", h.OutputSchema)
	}
	if j := found["watercooler_join"]; j == nil || !strings.Contains(j.Description, "watercooler_help") {
		t.Errorf("watercooler_join description does not mention watercooler_help")
	}
	if msg := testutil.CallErr(t, cs, "watercooler_who", nil); !strings.Contains(msg, "watercooler_help") {
		t.Errorf("not joined error: %s", msg)
	}
}

// Every path that tells agents when to check their inbox names the same three moments.
func TestInboxMomentsEverywhere(t *testing.T) {
	cs := connect(t)
	moments := []string{"unread messages", "after each step of your task that changes files", "before your final reply to the user"}
	texts := map[string]string{"instructions": cs.InitializeResult().Instructions, "guide": guideOf(t, cs)}
	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "watercooler_join" || tool.Name == "chat_inbox" {
			texts[tool.Name] = tool.Description
		}
	}
	_, texts["snippet"], _ = strings.Cut(texts["guide"], "## Snippet for instruction files")
	_, texts["guide"], _ = strings.Cut(texts["guide"], "## Receiving messages")
	texts["guide"], _, _ = strings.Cut(texts["guide"], "\n## ")
	for name, text := range texts {
		for _, m := range moments {
			if !strings.Contains(text, m) {
				t.Errorf("%s does not say %q", name, m)
			}
		}
	}
	if len(texts) != 5 {
		t.Errorf("%d texts, want 5", len(texts))
	}
}
