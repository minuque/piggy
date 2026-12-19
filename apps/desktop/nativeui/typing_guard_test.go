package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func newTypingGuardWorkbench(t *testing.T) (*Workbench, *ui.Tester, *promptCaptureClient) {
	t.Helper()
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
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
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Revision: 1,
	})
	wb.hub.Client = stub
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Frame()
	return wb, tt, stub
}

func raiseConfirm(hub interface {
	HandleExtensionUIRequest(string, gateway.ExtensionUIRequest)
}, id string) {
	hub.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{
		ID:      id,
		Method:  "confirm",
		Title:   "确认继续？",
		Message: "扩展请求测试",
	})
}

func TestTypingGuardHoldsConfirmWhileTypingAndReleasesOnIdle(t *testing.T) {
	wb, tt, _ := newTypingGuardWorkbench(t)
	tt.Type("正在输入的草稿")
	raiseConfirm(wb.hub, "req-1")
	tt.Frame()
	if wb.composer.Answering() {
		t.Fatal("confirm requested during typing must be held out of answer mode")
	}
	if !wb.board.HasActive() {
		t.Fatal("held confirm must still be drawn")
	}
	if got := wb.composer.Draft(); got != "正在输入的草稿" {
		t.Fatalf("draft changed while held: %q", got)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("第二行")
	tt.Frame()
	if !wb.composer.Multiline.Peek() {
		t.Fatal("typing into held draft must still switch the composer to multiline")
	}
	if wb.composer.Answering() {
		t.Fatal("composer rebuild while typing must not release the hold")
	}
	tt.Advance(1500 * time.Millisecond)
	if !wb.composer.Answering() {
		t.Fatal("idle must release the held confirm into answer mode")
	}
}

func TestTypingGuardSendsDraftWhileConfirmHeld(t *testing.T) {
	wb, tt, stub := newTypingGuardWorkbench(t)
	tt.Type("先发的草稿")
	raiseConfirm(wb.hub, "req-2")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		got := append([]string(nil), stub.prompts...)
		stub.mu.Unlock()
		if len(got) == 1 && got[0] == "先发的草稿" {
			tt.Frame()
			if !wb.board.HasActive() {
				t.Fatal("confirm must stay open after sending the held draft")
			}
			if !wb.composer.Answering() {
				t.Fatal("sending the draft must release the hold")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("draft was not sent while confirm was held")
}
