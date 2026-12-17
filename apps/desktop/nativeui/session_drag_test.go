package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSlightDragOnSessionRowKeepsClickSelection(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 2000},
			{ID: "s2", SessionName: "目标会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 1000},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.sidebar.SyncStatus(wb.hub)
	wb.sidebar.Rebuild(wb.hub)
	tt := ui.NewTester(wb.View, 1100, 720)

	r, ok := tt.Find("目标会话")
	if !ok {
		t.Fatal("target session not found")
	}
	from := r.Center()
	to := ui.Point{X: from.X, Y: from.Y + 5}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	tt.ReleaseButton(to, 0)
	tt.Frame()

	if got := wb.hub.ActiveSessionID; got != "s2" {
		t.Fatalf("active session = %q, want clicked s2 after slight drag", got)
	}
}
