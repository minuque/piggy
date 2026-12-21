package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSentMessageFliesFromComposer(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy-mygo`, Phase: "idle", Attached: true, Revision: 1})
	wb.hub.Client = &promptCaptureClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("并发出错")
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	input, _ := tt.Find("消息输入框")

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	start, ok := tt.Find("并发出错")
	if !ok || start.Y < input.Y-20 {
		t.Fatalf("the sent text must start at the composer (y≈%v), got %v", input.Y, start)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	end, _ := tt.Find("并发出错")
	if end.Y > 200 {
		t.Fatalf("the sent text must land in its bubble at the top, got %v", end)
	}

	tt.Advance(time.Second)
	tt.Frame()
	wb.transcript.ResetScroll()
	wb.transcript.SyncRows(wb.hub)
	tt.Frame()
	again, _ := tt.Find("并发出错")
	if again.Y > 200 {
		t.Fatalf("a bubble shown again later must not fly from the composer, got %v", again)
	}
}
