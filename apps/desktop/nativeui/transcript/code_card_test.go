package transcript

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func TestEditDiffAndWriteCodeCardsRender(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)

	patchJSON := json.RawMessage(`{"patch":"--- a/src/main.go\n+++ b/src/main.go\n@@ -1,2 +1,3 @@\n package main\n-func old() {}\n+func newOne() {}\n+func newTwo() {}\n"}`)
	editPatchEntry := &session.ToolCallEntry{
		CallID:   "e1",
		ToolName: "edit",
		Variant:  "edit",
		Target:   "main.go",
		Path:     "src/main.go",
		Details:  patchJSON,
	}
	editFallbackEntry := &session.ToolCallEntry{
		CallID:   "e2",
		ToolName: "edit",
		Variant:  "edit",
		Target:   "main.go",
		Path:     "src/main.go",
		Input:    json.RawMessage(`{"path":"src/main.go","edits":[{"oldText":"a := 1","newText":"a := 2\nb := 3"}]}`),
	}
	writeEntry := &session.ToolCallEntry{
		CallID:   "w1",
		ToolName: "write",
		Variant:  "edit",
		Target:   "hello.go",
		Path:     "src/hello.go",
		Input:    json.RawMessage(`{"path":"src/hello.go","content":"package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"}`),
	}
	readEntry := &session.ToolCallEntry{
		CallID:   "r1",
		ToolName: "read",
		Variant:  "read",
		Target:   "hello.go (1-5)",
		Path:     "src/hello.go",
		Output:   "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n",
	}

	var box1, box2, box3, box4 ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			box1 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k1", editPatchEntry) {
					t.Errorf("expected edit patch card to render")
				}
			})
			box2 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k2", editFallbackEntry) {
					t.Errorf("expected edit fallback card to render")
				}
			})
			box3 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k3", writeEntry) {
					t.Errorf("expected write code card to render")
				}
			})
			box4 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k4", readEntry) {
					t.Errorf("expected read code card to render")
				}
			})
		})
	}, 700, 1100)
	tt.Frame()

	for name, el := range map[string]ui.Element{"edit-patch": box1, "edit-fallback": box2, "write": box3, "read": box4} {
		b := el.LayoutBounds()
		if b.W < 600 || b.H < 60 {
			t.Errorf("%s card bounds too small: %+v", name, b)
		}
	}
}
