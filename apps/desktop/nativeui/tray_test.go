package nativeui

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type queueCaptureClient struct {
	promptCaptureClient
	mu         sync.Mutex
	moves      []string
	interrupts []string
	steers     []string
	removes    []string
	extResp    []gateway.ExtensionUIResponse
}

func (c *queueCaptureClient) MoveQueued(_ context.Context, _, queueID string, index int) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.moves = append(c.moves, queueID+":"+string(rune('0'+index)))
	c.mu.Unlock()
	return nil, nil
}

func (c *queueCaptureClient) InterruptQueued(_ context.Context, _, queueID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.interrupts = append(c.interrupts, queueID)
	c.mu.Unlock()
	return nil, nil
}

func (c *queueCaptureClient) SteerQueued(_ context.Context, _, queueID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.steers = append(c.steers, queueID)
	c.mu.Unlock()
	return nil, nil
}

func (c *queueCaptureClient) RemoveQueued(_ context.Context, _, queueID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.removes = append(c.removes, queueID)
	c.mu.Unlock()
	return nil, nil
}

func (c *queueCaptureClient) RespondExtensionUI(_ context.Context, _ string, resp gateway.ExtensionUIResponse) error {
	c.mu.Lock()
	c.extResp = append(c.extResp, resp)
	c.mu.Unlock()
	return nil
}

func newTrayTestWorkbench(t *testing.T, queue []gateway.QueuedMessage, w, h float32) (*Workbench, *ui.Tester, *queueCaptureClient) {
	t.Helper()
	client := &queueCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.Client = client
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: "/w/piggy", UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      "/w/piggy",
		Phase:    "turn",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Revision: 1,
		Queue:    queue,
	})
	tt := ui.NewTester(wb.View, w, h)
	t.Cleanup(tt.Close)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	return wb, tt, client
}

func TestQueueDragReorderAndCancel(t *testing.T) {
	queue := []gateway.QueuedMessage{
		{ID: "q1", Kind: "follow_up", Text: "第一条待发"},
		{ID: "q2", Kind: "follow_up", Text: "第二条待发"},
		{ID: "q3", Kind: "follow_up", Text: "第三条待发"},
	}
	wb, tt, client := newTrayTestWorkbench(t, queue, 1100, 720)

	r1, ok := tt.Find("第一条待发")
	if !ok {
		t.Fatal("first queued row not found")
	}
	r3, ok := tt.Find("第三条待发")
	if !ok {
		t.Fatal("third queued row not found")
	}

	from := rectCenter(r3)
	to := ui.Point{X: r1.X + r1.W/2, Y: r1.Y + 2}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.ReleaseButton(to, 0)
	tt.Frame()
	time.Sleep(50 * time.Millisecond)
	client.mu.Lock()
	if len(client.moves) != 0 {
		client.mu.Unlock()
		t.Fatalf("Esc should cancel drag, got moves=%v", client.moves)
	}
	client.mu.Unlock()

	tt.PressButton(from, 0, 1)
	out := ui.Point{X: 40, Y: r1.Y + 2}
	tt.MoveTo(out)
	tt.ReleaseButton(out, 0)
	tt.Frame()
	time.Sleep(50 * time.Millisecond)
	client.mu.Lock()
	if len(client.moves) != 0 {
		client.mu.Unlock()
		t.Fatalf("letting go beside the list should cancel the drag, got moves=%v", client.moves)
	}
	client.mu.Unlock()

	above := ui.Point{X: to.X, Y: 80}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(above)
	tt.Frame()
	tt.ReleaseButton(above, 0)
	tt.Frame()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		client.mu.Lock()
		n := len(client.moves)
		got := append([]string(nil), client.moves...)
		client.mu.Unlock()
		if n > 0 {
			if got[0] != "q3:0" {
				t.Fatalf("expected q3 moved to 0, got %v", got)
			}
			if wb.hub.ActiveQueue()[0].ID != "q3" {
				t.Fatalf("expected local reorder first item q3, got %s", wb.hub.ActiveQueue()[0].ID)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("drag reorder did not invoke MoveQueued")
}

func TestQueueEditingRowCannotBeDragged(t *testing.T) {
	queue := []gateway.QueuedMessage{
		{ID: "q1", Kind: "follow_up", Text: "可拖动一条"},
		{ID: "q2", Kind: "follow_up", Text: "正在编辑一条"},
	}
	wb, tt, client := newTrayTestWorkbench(t, queue, 1100, 720)
	wb.hub.BeginQueueEdit("q2")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	if !tt.HasText(locales.QueueEditingBadge()) {
		t.Fatal("editing badge not rendered on editing row")
	}
	r2, ok := tt.Find("正在编辑一条")
	if !ok {
		t.Fatal("editing row not found")
	}
	r1, ok := tt.Find("可拖动一条")
	if !ok {
		t.Fatal("first row not found")
	}
	tt.MoveTo(rectCenter(r2))
	if got := tt.Cursor(); got == style.CursorGrab {
		t.Fatalf("editing row must not show grab cursor, got %v", got)
	}
	tt.PressButton(rectCenter(r2), 0, 1)
	tt.MoveTo(ui.Point{X: r1.X + r1.W/2, Y: r1.Y + 2})
	tt.ReleaseButton(ui.Point{X: r1.X + r1.W/2, Y: r1.Y + 2}, 0)
	tt.Frame()
	time.Sleep(50 * time.Millisecond)
	client.mu.Lock()
	defer client.mu.Unlock()
	if len(client.moves) != 0 {
		t.Fatalf("editing row must not drag-reorder, got %v", client.moves)
	}
}

func TestQueueUpArrowEditWithoutHistoryConflict(t *testing.T) {
	wb, tt, _ := newTrayTestWorkbench(t, nil, 1100, 720)
	wb.hub.PushPromptHistory("s1", "旧历史消息")
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if got := wb.composer.Draft(); got != "旧历史消息" {
		t.Fatalf("with empty queue, Up should recall history, got %q", got)
	}
	if wb.hub.EditingQueue() {
		t.Fatal("with empty queue, Up must not enter queue edit")
	}

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: "/w/piggy", Phase: "turn", Attached: true, Revision: 2,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Queue: []gateway.QueuedMessage{
			{ID: "q1", Kind: "follow_up", Text: "第一条排队"},
			{ID: "q2", Kind: "follow_up", Text: "最后一条排队"},
		},
	})
	tt.Frame()

	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if wb.hub.EditingQueue() {
		t.Fatal("when draft is non-empty, Up must navigate history instead of editing queue")
	}

	wb.composer.Reset("")
	wb.hub.Draft = ""
	wb.hub.Bucket("s1").HistoryCursor = -1
	wb.hub.SaveActiveToBucket()
	tt.Frame()
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("refocus composer: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if got := wb.composer.Draft(); got != "旧历史消息" || wb.hub.EditingQueue() {
		t.Fatalf("empty input Up must recall history even with a queue, got %q", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if !wb.hub.EditingQueue() || wb.hub.EditingQueueID() != "q2" {
		t.Fatalf("Alt+Up should retrieve last queued message q2, editing=%q", wb.hub.EditingQueueID())
	}
	if got := wb.composer.Draft(); got != "最后一条排队" {
		t.Fatalf("retrieved draft = %q, want 最后一条排队", got)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if wb.hub.EditingQueue() {
		t.Fatal("Esc should cancel queue edit")
	}
}

func TestQueueCollapsesWhenAskActiveAndKeyboardAccessible(t *testing.T) {
	queue := []gateway.QueuedMessage{
		{ID: "q1", Kind: "follow_up", Text: "待发一"},
		{ID: "q2", Kind: "follow_up", Text: "待发二"},
	}
	wb, tt, client := newTrayTestWorkbench(t, queue, 1100, 720)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: "/w/piggy", Phase: "turn", Attached: true, Revision: 2,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Transcript: []gateway.TranscriptItem{
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{
				{Type: "toolCall", ToolCallID: "call-1", ToolName: "ask_user_question", Input: []byte(`{"questions":[{"header":"选择","question":"选哪个方案？","options":[{"label":"方案A"},{"label":"方案B"}]}]}`)},
			}},
			{ID: "tr-1", Role: "tool", ToolCallID: "call-1", ToolName: "ask_user_question", Status: "running"},
		},
		Queue: queue,
	})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	wantCollapsed := locales.QueueCollapsedCount(2)
	if !tt.HasText(wantCollapsed) {
		t.Fatalf("expected collapsed queue label %q when ask is active", wantCollapsed)
	}
	if tt.HasText("待发一") {
		t.Fatal("queued items should be collapsed when ask is active")
	}
	if err := tt.Click(wantCollapsed); err != nil {
		t.Fatalf("expand collapsed queue: %v", err)
	}
	tt.Frame()
	if !tt.HasText("待发一") {
		t.Fatal("clicking collapsed row should reveal queued items")
	}

	if err := tt.Click(locales.BoardCollapse()); err != nil {
		t.Fatalf("click collapse question: %v", err)
	}
	tt.Frame()
	if tt.HasText("方案A") {
		t.Fatal("collapsing ask should hide options")
	}
	if !tt.HasText("选哪个方案？") {
		t.Fatal("collapsing ask should keep question title")
	}
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("composer should stay focusable when ask collapsed: %v", err)
	}
	tt.Type("我的其他回答")
	tt.Frame()
	if got := wb.composer.Draft(); got != "我的其他回答" {
		t.Fatalf("typing while ask collapsed failed: %q", got)
	}

	wb.hub.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{
		ID:     "confirm-kb",
		Method: "confirm",
		Title:  "确认执行？",
	})
	tt.Advance(1600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText(locales.BoardDeny()) || !tt.HasText(locales.BoardAllow()) {
		t.Fatal("confirm row should show deny and allow actions")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		client.mu.Lock()
		n := len(client.extResp)
		var resp gateway.ExtensionUIResponse
		if n > 0 {
			resp = client.extResp[0]
		}
		client.mu.Unlock()
		if n > 0 {
			if resp.Confirmed == nil || !*resp.Confirmed {
				t.Fatalf("Enter on confirm must allow, got %+v", resp)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Enter on confirm did not submit allow response")
}

func TestTrayScrollsWhenTallerThanHalfWindow(t *testing.T) {
	queue := make([]gateway.QueuedMessage, 0, 8)
	for i := range 8 {
		queue = append(queue, gateway.QueuedMessage{
			ID:   "q" + string(rune('1'+i)),
			Kind: "follow_up",
			Text: "长队列项 " + strings.Repeat("文字", 3),
		})
	}
	wb, tt, _ := newTrayTestWorkbench(t, queue, 900, 420)
	wb.composer.Queue.Expanded.Set(true)
	wb.connError.Set("与本机网关断开连接")
	wb.board.Outdated.Set(wb.board.Outdated.Peek())
	wb.hub.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{
		ID:      "confirm-long",
		Method:  "confirm",
		Title:   "确认长说明？",
		Message: strings.Repeat("这是一段较长的确认说明内容，需要限高并允许滚动查看。\n", 12),
	})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	input, ok := tt.Find("消息输入框")
	if !ok {
		t.Fatal("composer input missing when tray is tall")
	}
	if input.Y+input.H > 420 {
		t.Fatalf("composer input clipped below window: rect=%v", input)
	}
}

func TestTrayAppearingKeepsComposition(t *testing.T) {
	wb, tt, _ := newTrayTestWorkbench(t, nil, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("ni", 2)
	tt.Frame()
	wb.connError.Set("与本机网关断开连接")
	tt.Frame()
	if !tt.Focused("消息输入框") {
		t.Fatal("a notice appearing took the focus from the input")
	}
	tt.Type("你")
	tt.Frame()
	if got := wb.composer.Draft(); got != "你" {
		t.Fatalf("draft = %q, want the composed text once", got)
	}
}

func TestQueueArrivingMidCollapseKeepsInputPinned(t *testing.T) {
	wb, tt, _ := newTrayTestWorkbench(t, nil, 1100, 720)
	rest, ok := tt.Find("消息输入框")
	if !ok {
		t.Fatal("composer input not found")
	}
	wb.composer.Multiline.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	wb.composer.Multiline.Set(false)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	wb.composer.Queue.Items.Set([]gateway.QueuedMessage{{ID: "q1", Kind: "follow_up", Text: "待发一"}})
	for i := range 6 {
		tt.Frame()
		input, ok := tt.Find("消息输入框")
		if !ok {
			t.Fatalf("frame %d: input missing", i)
		}
		if dy := input.Y - rest.Y; dy > 1 || dy < -1 {
			t.Fatalf("frame %d: input moved to %v, want %v", i, input.Y, rest.Y)
		}
		row, ok := tt.Find("待发一")
		if !ok || row.Y+row.H > input.Y {
			t.Fatalf("frame %d: queued row %v overlaps the input at %v", i, row, input.Y)
		}
		tt.Advance(50 * time.Millisecond)
	}
}

func TestQueueDragDownLandsBeforeTheRowBelowTheLine(t *testing.T) {
	queue := []gateway.QueuedMessage{
		{ID: "st", Kind: "steer", Text: "引导一条"},
		{ID: "q1", Kind: "follow_up", Text: "第一条待发"},
		{ID: "q2", Kind: "follow_up", Text: "第二条待发"},
		{ID: "q3", Kind: "follow_up", Text: "第三条待发"},
	}
	_, tt, client := newTrayTestWorkbench(t, queue, 1100, 720)
	first, _ := tt.Find("第一条待发")
	third, ok := tt.Find("第三条待发")
	if !ok {
		t.Fatal("third queued row not found")
	}
	from, to := rectCenter(first), ui.Point{X: first.X + 40, Y: third.Y - 4}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	tt.Frame()
	tt.ReleaseButton(to, 0)
	tt.Frame()
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		client.mu.Lock()
		got := append([]string(nil), client.moves...)
		client.mu.Unlock()
		if len(got) > 0 {
			if got[0] != "q1:1" {
				t.Fatalf("dragging the first message between the second and third must give q1:1, got %v", got)
			}
			return
		}
	}
	t.Fatal("dragging down did not reorder")
}

func TestQueueRowInterruptsInOneClick(t *testing.T) {
	_, tt, client := newTrayTestWorkbench(t, []gateway.QueuedMessage{{ID: "q1", Kind: "follow_up", Text: "马上发这条"}}, 1100, 720)
	row, ok := tt.Find("马上发这条")
	if !ok {
		t.Fatal("queued row not found")
	}
	tt.MoveTo(rectCenter(row))
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.QueueInterruptAndSend()); err != nil {
		t.Fatalf("interrupt must be a button on the row itself: %v", err)
	}
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		client.mu.Lock()
		got := append([]string(nil), client.interrupts...)
		client.mu.Unlock()
		if len(got) > 0 {
			if got[0] != "q1" {
				t.Fatalf("interrupted %v, want q1", got)
			}
			return
		}
	}
	t.Fatal("clicking interrupt did nothing")
}
