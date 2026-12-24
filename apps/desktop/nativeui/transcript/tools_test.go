package transcript

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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
		ID:   "g1",
		Role: "tools",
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

func TestToolStepFileLinkClicksAndFocusSeparately(t *testing.T) {
	now := time.Now().UnixMilli()
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	var opened []string
	st.OnOpenFile = func(p string, line int) { opened = append(opened, p) }
	hub := session.NewHub(nil, "", session.HubHooks{})
	row := session.TimelineRow{
		ID: "g1", Role: "tools",
		Steps: []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{
			CallID: "r1", ToolName: "read", Variant: "read", Verb: "读",
			Target: "theme/palette.go", Path: "apps/desktop/nativeui/theme/palette.go",
			Input:     json.RawMessage(`{"path":"apps/desktop/nativeui/theme/palette.go"}`),
			Output:    "package theme",
			StartedAt: now - 100, EndedAt: now,
		}}},
	}
	tt := ui.NewTester(func() {
		acc := ui.AccordionBase()
		acc.Root.Style(style.Width(style.Fill)).Children(func() {
			items := stepItems(row)
			viewToolStep(acc, ts, st, hub, items[0].Key, ui.NewStore(items[0]))
		})
	}, 640, 200)
	defer tt.Close()
	tt.Frame()

	linkLabel := locales.CommonOpenFile() + " apps/desktop/nativeui/theme/palette.go"
	if err := tt.Click(linkLabel); err != nil {
		t.Fatalf("click file link: %v", err)
	}
	if len(opened) != 1 || opened[0] != "apps/desktop/nativeui/theme/palette.go" {
		t.Fatalf("expected file link to open target once, got %v", opened)
	}
	if isExpanded(hub, "step:g1:tl:0") {
		t.Fatalf("clicking file link must not toggle step expansion")
	}

	tt.ClickAt(ui.Point{X: 520, Y: 16})
	tt.Advance(250 * time.Millisecond)
	if !isExpanded(hub, "step:g1:tl:0") {
		t.Fatalf("clicking row outside file link must expand step")
	}
	if len(opened) != 1 {
		t.Fatalf("clicking row outside file link must not open file, got %v", opened)
	}
	if _, ok := tt.Find("apps/desktop/nativeui/theme/palette.go"); !ok {
		t.Fatalf("expected expanded step code card header to render, got %q", tt.Texts())
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(opened) != 2 {
		t.Fatalf("keyboard tab+enter must reach and activate file link, got opened=%v", opened)
	}
	if !isExpanded(hub, "step:g1:tl:0") {
		t.Fatalf("activating file link with keyboard must not toggle step")
	}
}

func TestFailedCountPartsWrapsNumber(t *testing.T) {
	pre, num, suf := failedCountParts(3)
	if pre != "(" || num != "3" || suf != " 个失败)" {
		t.Fatalf("unexpected failedCountParts(3): %q %q %q", pre, num, suf)
	}
}

func TestShellRowMergesStatusIntoCommandLine(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	exit2 := 2
	slot := newRowSlot(session.TimelineRow{
		ID: "sh1", Role: "shell",
		Item: &gateway.TranscriptItem{
			ID: "sh1", Role: "shell", Status: "done",
			Command: "go test ./...", Output: "FAIL",
			ExitCode: &exit2, ExcludeFromContext: true,
		},
	})
	tt := ui.NewTester(func() { viewShellRow(ts, st, nil, slot) }, 680, 200)
	defer tt.Close()
	tt.Frame()

	cmdRect, ok := tt.Find("$ go test ./...")
	if !ok {
		t.Fatalf("missing shell command in %q", tt.Texts())
	}
	statusRect, ok := tt.Find(locales.ShellExitCode("2"))
	if !ok {
		t.Fatalf("missing exit code status in %q", tt.Texts())
	}
	if _, ok := tt.Find(locales.ShellExcluded() + " · "); !ok {
		t.Fatalf("missing excluded prefix in %q", tt.Texts())
	}
	if diff := statusRect.Y - cmdRect.Y; diff < -8 || diff > 8 {
		t.Fatalf("expected status on same row as command: cmd=%+v status=%+v", cmdRect, statusRect)
	}
	if statusRect.X <= cmdRect.X {
		t.Fatalf("expected status right of command: cmd=%+v status=%+v", cmdRect, statusRect)
	}
}
