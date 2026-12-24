package board

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestWorkBarCountsAllTypesAndShowsWaitingRowAbove(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{
		ListTerminals: func(sessionID string) []session.TerminalSnapshot {
			return []session.TerminalSnapshot{
				{ID: "term-1", SessionID: sessionID, Title: "官网", Command: "pnpm dev", Status: "running", Ports: []int{5173}},
			}
		},
	})
	hub.ActiveSessionID = "s-disp"
	hub.Dispatcher = &gateway.SessionMetadata{ID: "s-disp", Dispatcher: true}
	hub.Sessions = []gateway.SessionMetadata{{ID: "s-disp", Dispatcher: true, Cwd: `G:\repo`}}
	hub.Dispatches = []gateway.DispatchRecord{
		{ID: "d-wait", ChildSessionID: "s-ask", Title: "升级依赖", Status: gateway.DispatchWaiting, ProjectCwd: `G:\repo`},
		{ID: "d-run", ChildSessionID: "s-run", Title: "修测试", Status: gateway.DispatchRunning, ProjectCwd: `G:\repo`},
	}
	hub.Subagents = []gateway.SessionMetadata{
		{ID: "sub-done", ParentSessionID: "s-disp", Subagent: true, SubagentInfo: &gateway.SubagentInfo{Name: "docs", Outcome: "idle"}},
	}

	bar := newSubagentBar()
	bar.Sync(hub)
	if !bar.Shown() {
		t.Fatal("expected work bar shown")
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(760)).Children(func() {
			ViewSubagents(ts, bar, hub)
		})
	}, 800, 500)
	defer tt.Close()
	tt.Frame()

	waitRect, ok := tt.Find("等你处理")
	if !ok {
		t.Fatalf("missing waiting bar, got %q", tt.Texts())
	}
	mainRect, ok := tt.Find("2 项后台工作运行中")
	if !ok {
		t.Fatalf("missing combined running count (dispatch+terminal), got %q", tt.Texts())
	}
	if waitRect.Y >= mainRect.Y {
		t.Fatalf("waiting bar must appear above main bar: wait=%+v main=%+v", waitRect, mainRect)
	}
	if _, ok := tt.Find("去确认"); !ok {
		t.Fatalf("missing confirm action on waiting bar, got %q", tt.Texts())
	}
	if tt.HasText("全部归档") {
		t.Fatal("bar must start collapsed")
	}

	if err := tt.Click("详情"); err != nil {
		t.Fatalf("click details: %v", err)
	}
	tt.Frame()
	if !tt.HasText("全部归档") {
		t.Fatalf("expected archive-all action preserved in expanded list, got %q", tt.Texts())
	}
	if !tt.HasText("官网") || !tt.HasText("修测试") {
		t.Fatalf("expected terminal and dispatch rows in expanded list, got %q", tt.Texts())
	}
}

func TestWorkBarTerminalClickOpensPanelAndRunningSubagentShowsProgress(t *testing.T) {
	ts := theme.NewThemeState()
	var openedSes, openedTerm string
	hub := session.NewHub(nil, "", session.HubHooks{
		ListTerminals: func(sessionID string) []session.TerminalSnapshot {
			return []session.TerminalSnapshot{
				{ID: "term-1", SessionID: sessionID, Title: "官网", Command: "pnpm dev", Status: "running", Ports: []int{5173}},
			}
		},
		OpenTerminal: func(sessionID, termID string) {
			openedSes, openedTerm = sessionID, termID
		},
	})
	hub.ActiveSessionID = "s-main"
	hub.Subagents = []gateway.SessionMetadata{
		{ID: "sub-run", ParentSessionID: "s-main", Subagent: true, SubagentInfo: &gateway.SubagentInfo{
			Name: "reviewer",
			Progress: &gateway.RunProgress{
				Steps: []gateway.RunProgressStep{{Tool: "read", Target: "docs/CODEMAP.md"}},
			},
		}},
	}
	hub.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "sub-run", RunningSince: 1})

	bar := newSubagentBar()
	bar.Sync(hub)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(760)).Children(func() {
			ViewSubagents(ts, bar, hub)
		})
	}, 800, 500)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("详情"); err != nil {
		t.Fatalf("click details: %v", err)
	}
	tt.Frame()
	if !tt.HasText("正在读 docs/CODEMAP.md") {
		t.Fatalf("expected running subagent progress in expanded list, got %q", tt.Texts())
	}
	if err := tt.Click("官网"); err != nil {
		t.Fatalf("click terminal row: %v", err)
	}
	tt.Frame()
	if openedSes != "s-main" || openedTerm != "term-1" {
		t.Fatalf("expected OpenTerminal(s-main, term-1), got (%q, %q)", openedSes, openedTerm)
	}
}
