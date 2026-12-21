package transcript

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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

func TestToolStepDiffChipsStayLeftAfterShortSummary(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	now := time.Now().UnixMilli()
	row := session.TimelineRow{
		ID:    "g1",
		Role:  "tools",
		Steps: []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{
			CallID:    "c1",
			ToolName:  "edit",
			Verb:      "编辑",
			Target:    "drop.go",
			Added:     21,
			Removed:   29,
			StartedAt: now - 500,
			EndedAt:   now,
		}}},
	}
	slot := newRowSlot(row)
	tt := ui.NewTester(func() {
		acc := ui.AccordionBase()
		acc.Root.Style(style.Width(style.Fill)).Children(func() {
			items := stepItems(slot.Row.Get())
			item := ui.NewStore(items[0])
			viewToolStep(acc, ts, st, hub, items[0].Key, item)
		})
	}, 900, 200)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	summaryRect, ok := tt.Find("drop.go")
	if !ok {
		t.Fatalf("missing summary drop.go in %q", tt.Texts())
	}
	addRect, ok := tt.Find("+21")
	if !ok {
		t.Fatalf("missing +21 chip in %q", tt.Texts())
	}
	durRect, ok := tt.Find("<1s")
	if !ok {
		t.Fatalf("missing duration <1s in %q", tt.Texts())
	}
	if gap := addRect.X - (summaryRect.X + summaryRect.W); gap > 24 {
		t.Fatalf("diff chip drifted right: summary=%+v add=%+v dur=%+v gap=%.1f", summaryRect, addRect, durRect, gap)
	}
	if addRect.X >= durRect.X-100 {
		t.Fatalf("expected diff chip well left of duration: add=%+v dur=%+v", addRect, durRect)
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
