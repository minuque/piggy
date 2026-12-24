package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestShellPrefixStaysOutOfTheInput(t *testing.T) {
	wb, tt, _ := newTypingGuardWorkbench(t)
	defer tt.Close()
	want := func(step, shown, draft string) {
		t.Helper()
		tt.Frame()
		if got := wb.composer.PlainDraft(); got != shown {
			t.Fatalf("%s: input shows %q, want %q", step, got, shown)
		}
		if got := wb.composer.Draft(); got != draft || wb.hub.Draft != draft {
			t.Fatalf("%s: draft %q hub %q, want %q", step, got, wb.hub.Draft, draft)
		}
	}
	tt.Type("!")
	want("enter shell", "", "!")
	tt.Type("ls *.go _a_")
	want("type command", "ls *.go _a_", "!ls *.go _a_")
	tt.Key(0, ui.KeyHome)
	tt.Type("!")
	want("local only", "ls *.go _a_", "!!ls *.go _a_")
	if !wb.composer.ShellExcluded() || !tt.HasText("只在本地看") {
		t.Fatal("second ! must keep the output local")
	}
	tt.Key(0, ui.KeyBackspace)
	want("back to model", "ls *.go _a_", "!ls *.go _a_")
	tt.Key(0, ui.KeyBackspace)
	want("leave shell", "ls *.go _a_", wb.hub.Draft)
	if wb.composer.ShellMode() {
		t.Fatal("backspace at the start must leave shell mode")
	}
}

func TestShellDraftSurvivesAnswerMode(t *testing.T) {
	wb, tt, _ := newTypingGuardWorkbench(t)
	defer tt.Close()
	tt.Type("!!pwd")
	raiseConfirm(wb.hub, "req-shell")
	tt.Advance(2 * time.Second)
	if !wb.composer.Answering() || wb.composer.ShellMode() || wb.composer.PlainDraft() != "" {
		t.Fatalf("answer mode must not show the shell draft, got %q", wb.composer.PlainDraft())
	}
	if err := tt.Click("拒绝"); err != nil {
		t.Fatalf("deny: %v", err)
	}
	tt.Frame()
	if got := wb.composer.Draft(); got != "!!pwd" || wb.composer.PlainDraft() != "pwd" {
		t.Fatalf("shell draft lost: %q shown %q", got, wb.composer.PlainDraft())
	}
}

func TestConfirmIgnoresEnterUntilSettled(t *testing.T) {
	wb, tt, _ := newTypingGuardWorkbench(t)
	defer tt.Close()
	tt.Type("正在写")
	raiseConfirm(wb.hub, "req-enter")
	tt.Frame()
	for range 100 {
		if wb.composer.Answering() {
			break
		}
		tt.Advance(50 * time.Millisecond)
	}
	if !wb.composer.Answering() {
		t.Fatal("confirm was never released")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !wb.board.HasActive() {
		t.Fatal("Enter right after the confirm takes the keys must not allow it")
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if wb.board.HasActive() {
		t.Fatal("Enter must allow once the confirm has settled")
	}
}
