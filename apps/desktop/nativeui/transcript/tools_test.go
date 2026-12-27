package transcript

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestTextLanguageByContent(t *testing.T) {
	cases := []struct {
		text, path, want string
	}{
		{"{\n  \"query\": \"mygo\"\n}", "", "JSON"},
		{"[1, 2]", "", "JSON"},
		{"{not json", "", ""},
		{"diff --git a/x b/x\n--- a/x\n+++ b/x", "", "Diff"},
		{"package main", "main.go", "Go"},
		{"1. examples/gallery", "", ""},
	}
	for _, c := range cases {
		got := ""
		if l := textLanguage(c.text, c.path); l != nil {
			got = l.Name
		}
		if got != c.want {
			t.Fatalf("textLanguage(%q, %q) = %q, want %q", c.text, c.path, got, c.want)
		}
	}
}

func TestToolStepFileLinkAndNonFileTargets(t *testing.T) {
	cases := []struct {
		name  string
		entry *session.ToolCallEntry
		want  string
	}{
		{"read relative", &session.ToolCallEntry{ToolName: "read", Variant: "read", Path: "theme/palette.go"}, "theme/palette.go"},
		{"edit bare file", &session.ToolCallEntry{ToolName: "edit", Variant: "edit", Path: "Makefile"}, "Makefile"},
		{"command ignored", &session.ToolCallEntry{ToolName: "bash", Variant: "command", Path: "theme/palette.go"}, ""},
		{"dir no ext", &session.ToolCallEntry{ToolName: "grep", Variant: "search", Path: "apps/desktop/nativeui"}, ""},
		{"dir ls tool", &session.ToolCallEntry{ToolName: "ls", Variant: "search", Path: "apps/my.app"}, ""},
		{"trailing slash", &session.ToolCallEntry{ToolName: "read", Variant: "read", Path: "docs/"}, ""},
		{"url ignored", &session.ToolCallEntry{ToolName: "fetch", Variant: "tool", Path: "https://example.com/a.html"}, ""},
	}
	for _, c := range cases {
		if got := toolStepFilePath(c.entry); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
