package nativeui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
)

func TestComposerLineTransitionSmoothAndPinned(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      `G:\AICode\piggy-mygo`,
		Phase:    "idle",
		Attached: true,
		Revision: 1,
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}},
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "在的"}}},
		},
	})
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

type promptEchoClient struct{ promptCaptureClient }

func (c *promptEchoClient) Prompt(ctx context.Context, id, message, batch, requestID string) (*gateway.SessionSnapshot, error) {
	snap, err := c.CreateSession(ctx, `G:\AICode\piggy`)
	snap.ID, snap.Phase, snap.Revision = id, "turn", 2
	snap.Transcript = []gateway.TranscriptItem{{
		ID: "u1", Role: "user", Timestamp: time.Now().UnixMilli(),
		Content: []gateway.ContentPart{{Type: "text", Text: message}},
	}}
	return snap, err
}

func TestSentMessageKeepsOneBubbleWhenTheReplyCarriesIt(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "旧会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.Client = &promptEchoClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Advance(500 * time.Millisecond)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("只能有一个气泡")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	replaced := func() bool {
		return slices.ContainsFunc(wb.transcript.ActivePane().RowsSig.Peek(), func(slot *transcript.RowSlot) bool { return slot.ID == "u1" })
	}
	for deadline := time.Now().Add(2 * time.Second); !replaced(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the reply never arrived")
		}
		tt.Frame()
	}
	users := 0
	for _, slot := range wb.transcript.ActivePane().RowsSig.Peek() {
		if slot.Role == "user" {
			users++
		}
	}
	if users != 1 {
		t.Fatalf("the sent message is in the transcript %d times, want once", users)
	}
	bubbles := func() []ui.Rect {
		var found []ui.Rect
		for _, info := range tt.AccessAll() {
			if info.Name == "只能有一个气泡" && info.Bounds.X > 300 {
				found = append(found, info.Bounds)
			}
		}
		return found
	}
	first := bubbles()
	for range 40 {
		at := bubbles()
		if len(at) != 1 {
			t.Fatalf("want one bubble while it settles, got %v", at)
		}
		if off := at[0].Y - first[0].Y; off > sentRise || off < -sentRise {
			t.Fatalf("the bubble must not jump when the reply takes it over: %v after %v", at[0], first[0])
		}
		tt.Advance(16 * time.Millisecond)
	}
}

func newQueuedWorkbench(t *testing.T) *ui.Tester {
	t.Helper()
	wb, tt, _ := newTypingGuardWorkbench(t)
	wb.hub.Client = &queueCaptureClient{}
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
	tt.Advance(400 * time.Millisecond)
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

func findInMainArea(tt *ui.Tester, text string) (ui.Rect, bool) {
	edge, ok := tt.Find(locales.SidebarResize())
	if !ok {
		return ui.Rect{}, false
	}
	for _, info := range tt.AccessAll() {
		if info.Name == text && info.Bounds.X >= edge.X {
			return info.Bounds, true
		}
	}
	return ui.Rect{}, false
}

func TestWelcomeHomeSplitAndSettle(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "旧会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200},
		},
	})
	wb.hub.Client = &promptCaptureClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	homeInput, ok := tt.Find("消息输入框")
	if !ok {
		t.Fatal("welcome home composer input not found")
	}
	if homeInput.Y > 520 {
		t.Fatalf("expected welcome home composer optically centered, got y=%v", homeInput.Y)
	}
	if _, ok := tt.Find(locales.HomeSwitchProject()); !ok {
		t.Fatal("expected inline project switcher in welcome home greeting")
	}

	filesLabel := "piggy · " + locales.ComposerOpenFiles()
	if _, ok := tt.AccessNamed(filesLabel); ok {
		t.Fatal("welcome home must not repeat the project under the composer")
	}
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus welcome home composer: %v", err)
	}
	tt.Type("首页直接开打")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	startBubble, ok := findInMainArea(tt, "首页直接开打")
	if !ok || startBubble.Y > 200 {
		t.Fatalf("the first bubble must appear in its place near the top, not travel from the composer, got ok=%v rect=%v", ok, startBubble)
	}
	last, moving := homeInput.Y, 0
	for range 40 {
		tt.Advance(16 * time.Millisecond)
		attach, ok := tt.Find(locales.ComposerAddAttachment())
		if !ok {
			t.Fatal("composer attach button lost while settling")
		}
		if attach.Y < last-1 {
			t.Fatalf("composer bounced back up while settling: %v after %v", attach.Y, last)
		}
		if attach.Y > last+1 {
			moving++
		}
		last = attach.Y
	}
	if moving < 5 {
		t.Fatalf("composer jumped to the bottom instead of sliding: moved in %d frames", moving)
	}

	bubble, ok := findInMainArea(tt, "首页直接开打")
	if !ok || bubble.Y > 200 {
		t.Fatalf("expected first message bubble near top, got ok=%v rect=%v", ok, bubble)
	}
	if _, ok := tt.AccessNamed(filesLabel); !ok {
		t.Fatal("the project must show under the composer once the session starts")
	}
	settledInput, ok := tt.Find("消息输入框")
	if !ok {
		t.Fatal("bottom composer input not found after send")
	}
	if settledInput.Y <= homeInput.Y+100 {
		t.Fatalf("expected composer to settle to bottom: homeY=%v settledY=%v", homeInput.Y, settledInput.Y)
	}
	if settledInput.H >= homeInput.H-8 {
		t.Fatalf("expected composer to morph to single-line pill: homeH=%v settledH=%v", homeInput.H, settledInput.H)
	}
}

func TestWelcomeHomeProjectPopoverSwitch(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "甲", Cwd: "/w/piggy", UpdatedAt: 200},
			{ID: "s2", SessionName: "乙", Cwd: "/w/other-repo", UpdatedAt: 100},
		},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	if err := tt.Click(locales.HomeSwitchProject()); err != nil {
		t.Fatalf("click inline project switcher: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("other-repo"); err != nil {
		t.Fatalf("pick other-repo in popover: %v", err)
	}
	tt.Frame()
	if got := wb.header.Cwd.Peek(); got != "other-repo" {
		t.Fatalf("header project after switch = %q, want other-repo", got)
	}
}

func newIdleWorkbench(t *testing.T, transcript []gateway.TranscriptItem) (*Workbench, *ui.Tester) {
	t.Helper()
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true, Revision: 1, Transcript: transcript})
	wb.hub.Client = &promptCaptureClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	tt.Frame()
	return wb, tt
}

const sentRise = 10

func TestSentMessageSettlesInPlace(t *testing.T) {
	wb, tt := newIdleWorkbench(t, nil)
	for i, text := range []string{"第一条消息", "第二条消息", "第三条消息"} {
		wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true, Revision: 2 + i})
		if err := tt.Focus("消息输入框"); err != nil {
			t.Fatalf("focus composer: %v", err)
		}
		tt.Type(text)
		tt.Advance(time.Second)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		start, ok := findInMainArea(tt, text)
		if !ok {
			t.Fatalf("message %d not drawn", i+1)
		}
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		end, _ := findInMainArea(tt, text)
		if rise := start.Y - end.Y; rise < 0 || rise > sentRise || start.X != end.X {
			t.Fatalf("message %d must only rise a few pixels into place, went from %v to %v", i+1, start, end)
		}
	}
}

func TestSentBubbleKeepsItsLayoutWhileItSettles(t *testing.T) {
	history := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}},
		{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: strings.Repeat("前面的一段回复。", 400)}}},
	}
	for name, lines := range map[string][]string{
		"plain":    {"长文开头" + strings.Repeat("这是一段会折行的很长的文字", 14)},
		"markdown": {"# 长文开头", "- 列表甲", "- 列表乙", "**加粗**和`代码`"},
	} {
		t.Run(name, func(t *testing.T) {
			_, tt := newIdleWorkbench(t, history)
			if err := tt.Focus("消息输入框"); err != nil {
				t.Fatalf("focus composer: %v", err)
			}
			for i, line := range lines {
				if i > 0 {
					tt.Key(ui.Shift, ui.KeyEnter)
				}
				tt.Type(line)
			}
			tt.Advance(time.Second)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			bubble := func() ui.Rect {
				t.Helper()
				edge, _ := tt.Find(locales.SidebarResize())
				var found ui.Rect
				for _, info := range tt.AccessAll() {
					if strings.Contains(info.Name, "长文开头") && info.Bounds.X >= edge.X {
						found = info.Bounds
					}
				}
				if found.W == 0 {
					t.Fatal("sent bubble not drawn")
				}
				return found
			}
			tt.Frame()
			first := bubble()
			last := first
			for range 40 {
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
				at := bubble()
				if off := func(a, b float32) bool { return max(a-b, b-a) > 0.5 }; off(at.X, first.X) || off(at.W, first.W) || off(at.H, first.H) {
					t.Fatalf("the bubble must only move up while it settles, laid out again from %v to %v", first, at)
				}
				if at.Y > last.Y+1 {
					t.Fatalf("the bubble fell back while settling: %v after %v", at, last)
				}
				last = at
			}
		})
	}
}

func TestComposerRisesToTheNewSessionPageInOneSweep(t *testing.T) {
	wb, tt := newIdleWorkbench(t, []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}},
	})
	wb.hub.Client = nil
	wb.hub.OpenDraftSession(`G:\AICode\piggy`)
	tt.Frame()
	attach, _ := tt.Find(locales.ComposerAddAttachment())
	start, last, step, slowing := attach.Y, attach.Y, float32(0), false
	for range 45 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		attach, _ = tt.Find(locales.ComposerAddAttachment())
		next := last - attach.Y
		if next < -1 {
			t.Fatalf("composer dropped back while rising: %v after %v", attach.Y, last)
		}
		if next < step-2 {
			slowing = true
		}
		if slowing && next > step+4 {
			t.Fatalf("composer sped up again after slowing: step %v after %v, its growing height must not restart the rise", next, step)
		}
		last, step = attach.Y, next
	}
	if start-last < 100 {
		t.Fatalf("composer did not rise to the welcome position: %v to %v", start, last)
	}
}
