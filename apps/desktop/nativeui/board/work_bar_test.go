package board

import (
	"testing"
	"time"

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
		{ID: "d-wait", ChildSessionID: "s-ask", Title: "升级依赖", Status: gateway.DispatchWaiting, Question: "要不要一起升 React？", ProjectCwd: `G:\repo`},
		{ID: "d-wait-2", ChildSessionID: "s-ask-2", Title: "清理分支", Status: gateway.DispatchWaiting, ProjectCwd: `G:\repo`},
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
	if !tt.HasText("要不要一起升 React？") {
		t.Fatalf("waiting row must show what is being asked, got %q", tt.Texts())
	}
	if !tt.HasText("清理分支") {
		t.Fatalf("every waiting task needs its own row, got %q", tt.Texts())
	}
	if err := tt.Click("去确认 清理分支"); err != nil {
		t.Fatalf("second waiting row must have its own confirm action: %v", err)
	}
	if hub.ActiveSessionID != "s-ask-2" {
		t.Fatalf("confirm opened %q", hub.ActiveSessionID)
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

func TestWorkBarRowsPreviewAndRunningSubagentShowsProgress(t *testing.T) {
	ts := theme.NewThemeState()
	var previewed []session.WorkItem
	hub := session.NewHub(nil, "", session.HubHooks{
		ListTerminals: func(sessionID string) []session.TerminalSnapshot {
			return []session.TerminalSnapshot{
				{ID: "term-1", SessionID: sessionID, Title: "官网", Command: "pnpm dev", Status: "running", Ports: []int{5173}},
			}
		},
		PreviewWork: func(item session.WorkItem) { previewed = append(previewed, item) },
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
	for _, row := range []string{"官网", "reviewer"} {
		if err := tt.Click(row); err != nil {
			t.Fatalf("click %s row: %v", row, err)
		}
		tt.Frame()
	}
	if len(previewed) != 2 || previewed[0].TerminalID != "term-1" || previewed[1].SessionID != "sub-run" {
		t.Fatalf("rows must open the preview, got %+v", previewed)
	}
	if hub.ActiveSessionID != "s-main" || !bar.Open.Peek() {
		t.Fatal("previewing must keep the session and the expanded list")
	}
}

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
