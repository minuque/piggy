package board

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestWorkBarStopAllAsksFirst(t *testing.T) {
	ts := theme.NewThemeState()
	terms := []session.TerminalSnapshot{
		{ID: "term-1", Title: "官网", Command: "pnpm dev", Status: "running"},
		{ID: "term-2", Title: "文档", Command: "pnpm docs", Status: "running"},
	}
	var stopped []string
	hub := session.NewHub(nil, "", session.HubHooks{
		ListTerminals: func(string) []session.TerminalSnapshot { return terms },
		StopTerminal:  func(_, id string) { stopped = append(stopped, id) },
	})
	hub.ActiveSessionID = "s-main"
	bar := newSubagentBar()
	bar.Sync(hub)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(760)).Children(func() { ViewSubagents(ts, bar, hub) })
	}, 800, 500)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("全部停止"); err != nil {
		t.Fatalf("click stop all: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	if len(stopped) != 0 || !tt.HasText("停止 2 项后台工作？") {
		t.Fatalf("stop all must ask first, stopped %v, got %q", stopped, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if len(stopped) != 0 || bar.StopOpen.Peek() {
		t.Fatalf("cancel must stop nothing, got %v", stopped)
	}

	terms = terms[:1]
	bar.Sync(hub)
	tt.Frame()
	if err := tt.Click("停止"); err != nil {
		t.Fatalf("click stop: %v", err)
	}
	if len(stopped) != 1 || stopped[0] != "term-1" {
		t.Fatalf("a single item stops at once, got %v", stopped)
	}
}
