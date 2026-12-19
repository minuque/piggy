package nativeui

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func newQueuedWorkbench(t *testing.T) *ui.Tester {
	t.Helper()
	wb, tt, _ := newTypingGuardWorkbench(t)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      "/w/piggy",
		Phase:    "turn",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Revision: 2,
		Queue: []gateway.QueuedMessage{
			{ID: "q1", Kind: "follow_up", Text: "第一条排队消息"},
			{ID: "q2", Kind: "follow_up", Text: "第二条排队消息"},
			{ID: "q3", Kind: "follow_up", Text: "第三条排队消息"},
		},
	})
	tt.Frame()
	return tt
}

func rectCenter(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestQueuedMessageDragCursor(t *testing.T) {
	tt := newQueuedWorkbench(t)
	r, ok := tt.Find("第二条排队消息")
	if !ok {
		t.Fatal("queued message not drawn")
	}
	from := rectCenter(r)
	tt.MoveTo(from)
	if got := tt.Cursor(); got != style.CursorGrab {
		t.Fatalf("cursor over queued message = %v, want grab", got)
	}
	tt.PressButton(from, 0, 1)
	to := ui.Point{X: from.X - 300, Y: from.Y - 40}
	tt.MoveTo(to)
	if got := tt.Cursor(); got != style.CursorGrabbing {
		t.Fatalf("cursor while dragging = %v, want grabbing", got)
	}
	tt.ReleaseButton(to, 0)
	if got := tt.Cursor(); got == style.CursorGrabbing {
		t.Fatal("cursor should stop grabbing after the drop")
	}
}
