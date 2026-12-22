package nativeui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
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

func TestComposerLineTransitionSmoothAndPinned(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy-mygo`, Phase: "idle", Attached: true, Revision: 1})
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("第一行")
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	singleInput, ok := tt.Find("消息输入框")
	if !ok {
		t.Fatal("single-line input not found")
	}
	singleAttach, ok := tt.Find("添加附件")
	if !ok {
		t.Fatal("single-line attach button not found")
	}

	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	midInput, _ := tt.Find("消息输入框")
	midAttach, _ := tt.Find("添加附件")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	multiInput, _ := tt.Find("消息输入框")
	multiAttach, _ := tt.Find("添加附件")

	if multiInput.H <= singleInput.H+10 {
		t.Fatalf("expected multiline input taller than single-line: single=%v multi=%v", singleInput.H, multiInput.H)
	}
	if midInput.Y <= multiInput.Y+1 {
		t.Fatalf("single->multiline input snapped upward instead of animating: singleY=%v midY=%v multiY=%v", singleInput.Y, midInput.Y, multiInput.Y)
	}
	if dw := multiInput.W - midInput.W; dw > 4 || dw < -4 {
		t.Fatalf("multiline input width morphed unexpectedly: mid=%v multi=%v", midInput.W, multiInput.W)
	}
	if dy := midAttach.Y - singleAttach.Y; dy > 2 || dy < -2 {
		t.Fatalf("toolbar bottom button drifted on first multiline frame: single=%v mid=%v", singleAttach.Y, midAttach.Y)
	}
	if dy := multiAttach.Y - singleAttach.Y; dy > 2 || dy < -2 {
		t.Fatalf("toolbar bottom button drifted between single and multiline: single=%v multi=%v", singleAttach.Y, multiAttach.Y)
	}

	tt.Type("第二行")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("第三行")
	tt.Frame()
	growMid, _ := tt.Find("消息输入框")
	growMidAttach, _ := tt.Find("添加附件")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	growEnd, _ := tt.Find("消息输入框")

	if growEnd.H <= multiInput.H+10 {
		t.Fatalf("expected 3rd line to grow input height: 2line=%v 3line=%v", multiInput.H, growEnd.H)
	}
	if growMid.H >= growEnd.H-1 {
		t.Fatalf("multiline height growth snapped instead of animating: start=%v mid=%v end=%v", multiInput.H, growMid.H, growEnd.H)
	}
	if dy := growMidAttach.Y - singleAttach.Y; dy > 2 || dy < -2 {
		t.Fatalf("toolbar bottom button drifted during multiline growth: single=%v mid=%v", singleAttach.Y, growMidAttach.Y)
	}
}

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

func TestComposerFileDragShowsDropVeilAndStillTakesTheDrop(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.composer.DisabledSig.Set(false)
	tt.Frame()

	btn, ok := tt.Find(locales.ComposerAddAttachment())
	if !ok {
		t.Fatal("composer attach button not found")
	}
	at := ui.Point{X: btn.X + btn.W + 40, Y: btn.Y + btn.H/2}
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil shown before any drag")
	}
	if !tt.DragFiles(at) {
		t.Fatal("composer card does not take files")
	}
	tt.Frame()
	if !tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil not shown while files are dragged over the composer")
	}
	tt.DragFilesOut()
	tt.Advance(time.Second)
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil still shown after the files left")
	}

	tt.DragFiles(at)
	tt.Frame()
	file := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(at, file) {
		t.Fatal("drop veil swallows the file drop")
	}
}
