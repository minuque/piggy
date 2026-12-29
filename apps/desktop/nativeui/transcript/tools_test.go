package transcript

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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

func TestFailedCountFollowsNewFailures(t *testing.T) {
	failed := ui.NewSignal(1)
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { viewFailedCount(ts, failed.Get) }, 400, 100)
	defer tt.Close()
	for _, n := range []int{1, 2, 12} {
		failed.Set(n)
		tt.Frame()
		pre, num, suf := failedCountParts(n)
		if !tt.HasText(pre + num + suf) {
			t.Fatalf("%d steps failed but the group shows %q", n, tt.Texts())
		}
	}
}

func TestShowActivitySpinnerOnlyForSpecialActivities(t *testing.T) {
	st := NewState(nil, nil)
	st.AwaitingTurn.Set(true)
	if st.ShowActivitySpinner() {
		t.Fatal("awaiting turn must not show loading spinner")
	}
	st.AwaitingTurn.Set(false)
	if st.ShowActivitySpinner() {
		t.Fatal("default working state must not show loading spinner")
	}
	st.ExtWorking.Set("正在索引")
	if !st.ShowActivitySpinner() {
		t.Fatal("extension working state must show closed-ring spinner")
	}
	st.ExtWorking.Set("")
	st.Activity.Set(&gateway.SessionActivity{Kind: "compaction"})
	if !st.ShowActivitySpinner() {
		t.Fatal("compaction must show closed-ring spinner")
	}
	st.Activity.Set(&gateway.SessionActivity{Kind: "retry", Attempt: 1})
	if !st.ShowActivitySpinner() {
		t.Fatal("retry must show closed-ring spinner")
	}
}

func TestThoughtQuoteCapsHeight(t *testing.T) {
	st := NewState(nil, nil)
	ts := theme.NewThemeState()
	longThought := strings.Repeat("这是一段很长的思考内容，用于验证展开后不会撑爆列表高度。\n", 60)
	var holder ui.Element
	tt := ui.NewTester(func() {
		holder = ui.Box().Children(func() {
			viewThoughtQuote(ts, st, "cap-test", func() string { return longThought }, func() bool { return false })
		})
	}, 600, 800)
	defer tt.Close()
	tt.Frame()
	if h := holder.Bounds().H; h <= 0 || h > toolOutputMaxHeight+1 {
		t.Fatalf("thinking quote height = %.1f, want within (0, %.1f]", h, toolOutputMaxHeight)
	}
}
