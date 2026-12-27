package board

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestWorkBarAsksBeforeStopping(t *testing.T) {
	ts := theme.NewThemeState()
	terms := []session.TerminalSnapshot{
		{ID: "term-1", Title: "官网", Command: "pnpm dev", Status: "running"},
		{ID: "term-2", Title: "文档", Command: "pnpm docs", Status: "running"},
	}
	var stopped []string
	var asked []session.StopRequest
	hub := session.NewHub(nil, "", session.HubHooks{
		ListTerminals: func(string) []session.TerminalSnapshot { return terms },
		StopTerminal:  func(_, id string) { stopped = append(stopped, id) },
		ConfirmStop:   func(req session.StopRequest) { asked = append(asked, req) },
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
	terms = terms[:1]
	bar.Sync(hub)
	tt.Frame()
	if err := tt.Click("停止"); err != nil {
		t.Fatalf("click stop: %v", err)
	}
	if len(stopped) != 0 || len(asked) != 2 || len(asked[0].Items) != 2 || len(asked[1].Items) != 1 {
		t.Fatalf("every stop must ask first, stopped %v, asked %+v", stopped, asked)
	}
	hub.StopWork(asked[1])
	if len(stopped) != 1 || stopped[0] != "term-1" {
		t.Fatalf("confirmed stop = %v", stopped)
	}
}
