package nativeui

import (
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const notesReply = "先写盘再广播，见 `src/store/session.ts:12`。\n\n1. **写盘**成功\n2. 再广播\n"

func settle(tt *ui.Tester) {
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
}

func noteShot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("NOTE_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(dir + "/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_ = png.Encode(f, tt.Image())
}

func annotateLine(t *testing.T, tt *ui.Tester, prefix string) {
	t.Helper()
	for _, text := range tt.Texts() {
		if !strings.HasPrefix(text, prefix) {
			continue
		}
		r, _ := tt.Find(text)
		tt.Drag(ui.Point{X: r.X + 1, Y: r.Y + r.H/2}, ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
		settle(tt)
		noteShot(t, tt, "bar")
		if err := tt.Click("批注"); err != nil {
			t.Fatal(err)
		}
		settle(tt)
		return
	}
	t.Fatalf("no text starts with %q", prefix)
}

func TestNotesInsertMarkdownQuotes(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 2,
		Transcript: []gateway.TranscriptItem{
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: notesReply}}},
		},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	settle(tt)

	annotateLine(t, tt, "先写盘")
	tt.Compose("wei", 3)
	tt.Key(0, ui.KeyEnter)
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("enter while composing inserted %q", got)
	}
	tt.Compose("", 0)
	tt.Type("为什么")
	settle(tt)
	noteShot(t, tt, "editor")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	want := "> 先写盘再广播，见 `src/store/session.ts:12`。\n\n为什么"
	if got := wb.composer.Draft(); got != want {
		t.Fatalf("draft = %q, want %q", got, want)
	}

	annotateLine(t, tt, "再广播")
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if got := wb.composer.Draft(); got != want {
		t.Fatalf("escape changed the draft: %q", got)
	}

	annotateLine(t, tt, "再广播")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	tt.Type("接着写")
	settle(tt)
	noteShot(t, tt, "quoted")
	if got := wb.composer.Draft(); !strings.HasPrefix(got, want+"\n\n> ") || !strings.HasSuffix(got, "再广播\n\n接着写") {
		t.Fatalf("draft = %q", got)
	}
}
