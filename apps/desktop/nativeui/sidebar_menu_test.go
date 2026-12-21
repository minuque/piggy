package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSessionContextMenuCopiesID(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "sess-abc", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	tt.SetClipboard("before")

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	if err := tt.Click("复制会话 ID"); err != nil {
		t.Fatalf("click copy session id: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "sess-abc" {
		t.Fatalf("clipboard = %q, want session id", got)
	}
}

func TestSessionContextMenuOpensTree(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "sess-abc", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	if err := tt.Click("会话树"); err != nil {
		t.Fatalf("click session tree: %v", err)
	}
	tt.Frame()
	if wb.hub.ActiveSessionID != "sess-abc" || !wb.sessionTree.Open.Peek() {
		t.Fatalf("active = %q, tree open = %v", wb.hub.ActiveSessionID, wb.sessionTree.Open.Peek())
	}
}
