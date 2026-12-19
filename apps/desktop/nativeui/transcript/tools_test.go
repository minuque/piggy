package transcript

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestToolGroupHeaderStaysWithinChatWidthWhenChipsAppear(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	long := "Running bash pnpm --filter @piggy/desktop build:desktop with a very long target string that keeps going and going further"
	row := session.TimelineRow{
		ID:           "g1",
		Role:         "tools",
		Live:         true,
		SummaryLabel: "Ran 1 command",
		RunningLabel: long,
		Timestamp:    time.Now().UnixMilli() - 9000,
		Steps: []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{
			CallID: "c1", ToolName: "bash", Variant: "command", Running: true,
			LiveVerb: "Running", Verb: "Ran", Target: "pnpm build:desktop",
		}}},
	}
	slot := newRowSlot(row)
	tt := ui.NewTester(func() {
		viewToolGroupSlot(ts, st, hub, slot)
	}, 1000, 300)
	defer tt.Close()
	tt.Frame()
	tt.Advance(600 * time.Millisecond)

	colRight := 500 + ts.ChatMaxWidth.Get()/2
	if rect, ok := tt.Find(long); !ok || rect.X+rect.W > colRight+1 {
		t.Fatalf("settled header text outside chat width: %+v ok=%v colRight=%.1f", rect, ok, colRight)
	}

	withChips := row
	withChips.Added = 12345
	withChips.Removed = 6789
	slot.Row.Set(withChips)
	tt.Advance(600 * time.Millisecond)

	if rect, ok := tt.Find(long); !ok || rect.X+rect.W > colRight+1 {
		t.Errorf("header text outside chat width after chips appear: %+v ok=%v colRight=%.1f", rect, ok, colRight)
	}
	if rect, ok := tt.Find(long + " +12345 -6789"); !ok || rect.X+rect.W > colRight+1 {
		t.Errorf("header trigger outside chat width after chips appear: %+v ok=%v colRight=%.1f", rect, ok, colRight)
	}
}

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
