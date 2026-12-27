package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func stopWorkbench(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "main", SessionName: "主会话", Cwd: dropCwd, UpdatedAt: 9},
			{ID: "busy", ParentSessionID: "main", Subagent: true, SessionName: "忙碌代理", Cwd: dropCwd},
		},
		RunningSessions: map[string]int64{"busy": 1},
	})
	wb.hub.SelectSession("main")
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "main", Phase: "idle", Attached: true, Revision: 1})
	tt := ui.NewTester(wb.View, 1100, 720)
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	return wb, tt
}

func TestStopConfirmClosesWhenTheWorkEndsByItself(t *testing.T) {
	wb, tt := stopWorkbench(t)
	if err := tt.RightClick("忙碌代理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(locales.ComposerStop()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !wb.stopConfirm.open.Peek() || !tt.HasText(locales.WorkStopConfirm("忙碌代理")) {
		t.Fatalf("stopping a subagent must ask first, got %q", tt.Texts())
	}
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "busy"})
	tt.Advance(time.Second)
	if wb.stopConfirm.open.Peek() {
		t.Fatal("confirm must close once nothing is left to stop")
	}
}

func TestWorkBarFollowsTerminalChanges(t *testing.T) {
	wb, tt := stopWorkbench(t)
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "busy"})
	terms := []session.TerminalSnapshot{{ID: "term-1", Title: "官网", Status: "running"}}
	wb.hub.Hooks.ListTerminals = func(string) []session.TerminalSnapshot { return terms }
	bump := func() {
		wb.terminal.Rev.Update(func(v uint64) uint64 { return v + 1 })
		tt.Advance(time.Second)
	}
	bump()
	if len(wb.board.Subagents.Running.Peek()) != 1 {
		t.Fatal("a started terminal must show up in the work bar")
	}
	terms = nil
	bump()
	if len(wb.board.Subagents.Running.Peek()) != 0 {
		t.Fatal("终端关闭后后台栏要立刻更新，不能等重进会话")
	}
}
