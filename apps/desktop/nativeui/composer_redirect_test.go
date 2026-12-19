package nativeui

import (
	"strings"
	"testing"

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
	wb.hub.Connected = true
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
