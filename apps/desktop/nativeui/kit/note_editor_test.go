package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestNoteEditorDismissesOnlyWhatWasOpened(t *testing.T) {
	ts := theme.NewThemeState()
	shown, open, text := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal("残留的草稿")
	dismissed := 0
	tt := ui.NewTester(func() {
		ui.Show(shown, func() {
			NoteEditor(ts, ui.Box(), NoteEditorSpec{
				Open: open, Text: text,
				Fits:    func(string) bool { return true },
				Save:    func(bool) {},
				Cancel:  func() {},
				Dismiss: func() { dismissed++ },
			})
		})
	}, 600, 400)
	settle := func() { tt.Advance(300 * time.Millisecond) }
	settle()
	for range 3 {
		shown.Set(false)
		settle()
		shown.Set(true)
		settle()
	}
	if dismissed != 0 {
		t.Fatalf("mounting dismissed %d times", dismissed)
	}
	open.Set(true)
	settle()
	open.Set(false)
	settle()
	if dismissed != 1 {
		t.Fatalf("closing dismissed %d times", dismissed)
	}
}
