package nativeui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func chatRedirectWorkbench(t *testing.T) *Workbench {
	t.Helper()
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      `G:\AICode\piggy`,
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "faux", ID: "faux-1"},
		Revision: 1,
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "历史提问"}}},
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "历史回答"}}},
		},
	})
	return wb
}

func TestChatTypingFocusesComposerAndAppends(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("已有")
	tt.Frame()
	if got := wb.composer.Draft(); got != "已有" {
		t.Fatalf("draft = %q", got)
	}
	if err := tt.Click("历史回答"); err != nil {
		t.Fatalf("click transcript: %v", err)
	}
	tt.Type("新字")
	tt.Frame()
	if got := wb.composer.Draft(); got != "已有新字" {
		t.Fatalf("typed after transcript click = %q, want %q", got, "已有新字")
	}
	if !wb.composer.Input.Focused() {
		t.Fatal("composer input should have focus after typing")
	}
}

func TestChatPasteFocusesComposerAndAppends(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("前缀")
	tt.Frame()
	if err := tt.Click("历史回答"); err != nil {
		t.Fatalf("click transcript: %v", err)
	}
	tt.SetClipboard("**粘贴**内容")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := wb.composer.Draft(); got != "前缀**粘贴**内容" {
		t.Fatalf("pasted after transcript click = %q", got)
	}
	if !wb.composer.Input.Focused() {
		t.Fatal("composer input should have focus after paste")
	}
}

func TestChatPasteLongTextCollapsesFromTranscript(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("前缀")
	tt.Frame()
	if err := tt.Click("历史回答"); err != nil {
		t.Fatalf("click transcript: %v", err)
	}
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = "log line"
	}
	tt.SetClipboard(strings.Join(lines, "\n"))
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := wb.composer.PlainDraft(); got != "前缀" {
		t.Fatalf("long paste should collapse, draft = %q", got)
	}
	if _, ok := tt.Find("已粘贴 30 行"); !ok {
		t.Fatal("expected pasted-lines chip")
	}
}

func TestChatComposeFromTranscriptLandsInComposerOnce(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Click("历史回答"); err != nil {
		t.Fatalf("click transcript: %v", err)
	}
	tt.Compose("zhongwen", 8)
	tt.Frame()
	if !wb.composer.Input.Focused() {
		t.Fatal("composer input should have focus after composition starts")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Compose("", 0)
	tt.Type("中文输入")
	tt.Frame()
	if got := wb.composer.Draft(); got != "中文输入" {
		t.Fatalf("composed text = %q, want %q", got, "中文输入")
	}
}

func TestChatRedirectDoesNothingWhenComposerDisabled(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = false
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	tt.ClickAt(ui.Point{X: 700, Y: 300})
	tt.SetClipboard("不应粘贴")
	tt.Type("不应输入")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("disabled composer draft = %q", got)
	}
}

func TestWorkbenchChineseIMECompositionDoesNotSubmit(t *testing.T) {
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      `G:\AICode\piggy-mygo`,
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Revision: 1,
	})
	wb.hub.Client = stub

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}

	tt.Compose("zhongwen", 8)
	tt.Key(0, ui.KeyEnter)
	stub.mu.Lock()
	gotDuringIME := len(stub.prompts)
	stub.mu.Unlock()
	if gotDuringIME != 0 {
		t.Fatalf("IME Enter during composition must not submit, got %d prompts", gotDuringIME)
	}

	tt.Compose("", 0)
	tt.Type("中文输入测试")
	tt.Key(0, ui.KeyEnter)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		done := len(stub.prompts) == 1 && stub.prompts[0] == "中文输入测试"
		stub.mu.Unlock()
		if done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	t.Fatalf("expected committed Chinese prompt to submit, got %v", stub.prompts)
}

func TestWorkbenchPastedMarkdownSendsAsPasted(t *testing.T) {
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
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	pasted := "找到了两处调用。\n\n- `main.go` 负责创建窗口\n- `nativeui/app.go` 定义 `Workbench`\n\n**结论**：a_b_c 与 2*3 照原样。"
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if got := wb.composer.Draft(); got != pasted {
		t.Fatalf("pasted Markdown changed:\n got %q\nwant %q", got, pasted)
	}
	if !wb.composer.Multiline.Peek() {
		t.Fatal("multi-paragraph paste should switch the composer to multiline")
	}
}

func TestWorkbenchLongPasteCollapsesAndSendsInFull(t *testing.T) {
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy-mygo`, Phase: "idle", Attached: true, Revision: 1})
	wb.hub.Client = stub

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = fmt.Sprintf("log line %d *keep*", i)
	}
	pasted := strings.Join(lines, "\n")
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if got := wb.composer.PlainDraft(); got != "" {
		t.Fatalf("long paste should not land in the editor, got %q", got)
	}
	if _, ok := tt.Find("已粘贴 30 行"); !ok {
		t.Fatal("expected a pasted-lines chip")
	}
	if err := tt.Click("已粘贴 30 行"); err != nil {
		t.Fatalf("expand pasted chip: %v", err)
	}
	if got := wb.composer.Draft(); got != pasted {
		t.Fatalf("expanded paste should land in the editor as pasted:\n got %q\nwant %q", got, pasted)
	}
	if _, ok := tt.Find("已粘贴 30 行"); ok {
		t.Fatal("pasted chip should go once expanded")
	}
	wb.hub.Draft = ""
	wb.composer.Reset("")
	tt.Frame()
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("refocus composer: %v", err)
	}
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	tt.Type("看下这段日志")
	tt.Key(0, ui.KeyEnter)
	want := "看下这段日志\n\n" + pasted
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		done := len(stub.prompts) == 1 && stub.prompts[0] == want
		stub.mu.Unlock()
		if done {
			tt.Frame()
			if _, ok := tt.Find("已粘贴 30 行"); ok {
				t.Fatal("pasted chip should clear after sending")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	t.Fatalf("expected draft and pasted text sent together, got %q", stub.prompts)
}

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
