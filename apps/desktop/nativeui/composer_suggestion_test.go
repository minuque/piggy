package nativeui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const suggestedText = "跑一遍 e2e，过了就提交"

func suggest(wb *Workbench, revision int, phase string, suggestion *gateway.PromptSuggestion) {
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: phase, Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: revision, PromptSuggestion: suggestion,
	})
}

func suggestionTester(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	wb := chatRedirectWorkbench(t)
	suggest(wb, 2, "idle", &gateway.PromptSuggestion{ID: "p1", Text: suggestedText})
	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Frame()
	return wb, tt
}

func TestSuggestionTabFillsDraftWithoutSending(t *testing.T) {
	wb, tt := suggestionTester(t)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := wb.composer.Draft(); got != suggestedText {
		t.Fatalf("draft = %q", got)
	}
	if !wb.composer.Input.Focused() {
		t.Fatal("composer lost focus after Tab")
	}
	tt.Type("吧")
	tt.Frame()
	if got := wb.composer.Draft(); got != suggestedText+"吧" {
		t.Fatalf("draft after typing = %q", got)
	}
}

func TestSuggestionKeyClickFillsDraft(t *testing.T) {
	wb, tt := suggestionTester(t)
	if err := tt.Click("填入建议"); err != nil {
		t.Fatalf("click key: %v", err)
	}
	tt.Frame()
	if got := wb.composer.Draft(); got != suggestedText || !wb.composer.Input.Focused() {
		t.Fatalf("draft = %q focused = %v", got, wb.composer.Input.Focused())
	}
}

func TestSuggestionEscapeDismissesAndReleasesTab(t *testing.T) {
	wb, tt := suggestionTester(t)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("draft = %q", got)
	}
	if wb.composer.Input.Focused() {
		t.Fatal("Tab should move focus once the suggestion is dismissed")
	}
}

func TestSuggestionLeavesTypedDraftAlone(t *testing.T) {
	wb, tt := suggestionTester(t)
	tt.Type("自己写")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := wb.composer.Draft(); got != "自己写" {
		t.Fatalf("draft = %q", got)
	}
}

func TestSuggestionHiddenWhileRunning(t *testing.T) {
	wb, tt := suggestionTester(t)
	suggest(wb, 3, "turn", &gateway.PromptSuggestion{ID: "p1", Text: suggestedText})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("draft = %q", got)
	}
}

func TestSuggestionLongTextGrowsComposerAndFillsInFull(t *testing.T) {
	long := strings.Repeat("把图片解码也挪到后台线程，再跑一次滚动基准确认没有回退。", 8)
	wb, tt := suggestionTester(t)
	short := wb.composer.Input.Bounds().H
	suggest(wb, 3, "idle", &gateway.PromptSuggestion{ID: "p2", Text: long})
	for range 30 {
		tt.Frame()
	}
	grown := wb.composer.Input.Bounds().H
	if grown < short*2.9 || grown > short*3.1 {
		t.Fatalf("input height = %v, want three lines of %v", grown, short)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := wb.composer.Draft(); got != long {
		t.Fatalf("draft = %q", got)
	}
}

func TestSuggestionDismissShrinksComposer(t *testing.T) {
	wb, tt := suggestionTester(t)
	short := wb.composer.Input.Bounds().H
	suggest(wb, 3, "idle", &gateway.PromptSuggestion{ID: "p2", Text: strings.Repeat("再跑一次滚动基准确认没有回退。", 10)})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	for range 30 {
		tt.Frame()
	}
	if got := wb.composer.Input.Bounds().H; got != short || !wb.composer.Input.Focused() {
		t.Fatalf("height = %v focused = %v, want %v", got, wb.composer.Input.Focused(), short)
	}
}
