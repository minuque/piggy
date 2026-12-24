package transcript

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSyncBufferAppendsAndSlides(t *testing.T) {
	var full strings.Builder
	for i := range 400 {
		full.WriteString(strings.Repeat("x", i%17) + "line\r\n")
	}
	text := full.String()
	buf := editor.NewBuffer("")
	for _, next := range []string{text[:900], text[:1400], text[600:2000], text[4000:5500], "短", ""} {
		syncBuffer(buf, next)
		if want := strings.ReplaceAll(strings.ReplaceAll(next, "\r\n", "\n"), "\r", "\n"); buf.String() != want {
			t.Fatalf("buffer out of sync: got %d bytes, want %d", len(buf.String()), len(want))
		}
	}
}

func TestLiveToolKeepsItsCard(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	cases := []struct {
		name, tool string
		entry      func(text string) *session.ToolCallEntry
		shown      func() string
	}{
		{"bash", "bash", func(text string) *session.ToolCallEntry {
			return &session.ToolCallEntry{CallID: "c", ToolName: "bash", Variant: "command", Input: json.RawMessage(`{"command":"x"}`), Output: text, Running: true}
		}, func() string { return st.codeCache["bash:out"].state.Buffer.String() }},
		{"write", "write", func(text string) *session.ToolCallEntry {
			in, _ := json.Marshal(map[string]string{"path": "a.go", "content": text})
			return &session.ToolCallEntry{CallID: "c", ToolName: "write", Path: "a.go", Input: in, Running: true}
		}, func() string { return st.codeCache["write"].state.Buffer.String() }},
		{"edit", "edit", func(text string) *session.ToolCallEntry {
			in, _ := json.Marshal(map[string]string{"path": "a.go", "oldText": "a", "newText": text})
			return &session.ToolCallEntry{CallID: "c", ToolName: "edit", Path: "a.go", Input: in, Running: true}
		}, func() string { return st.diffCache["edit"].state.New.String() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := ui.NewSignalFunc(tc.entry("one"), nil)
			builds := 0
			tt := ui.NewTester(func() {
				live := ui.NewMemoFunc(src.Get, sameToolEntry)
				card := ui.NewMemoFunc(src.Get, sameToolCard)
				ui.DynamicOn(card.Get, func(e *session.ToolCallEntry) {
					builds++
					viewToolCard(ts, st, nil, tc.name, e, live.Get)
				})
			}, 600, 400)
			defer tt.Close()
			tt.Frame()
			for _, text := range []string{"one\ntwo", "one\ntwo\nthree"} {
				src.Set(tc.entry(text))
				tt.Frame()
				if got := tc.shown(); got != text {
					t.Fatalf("shows %q, want %q", got, text)
				}
			}
			if builds != 1 {
				t.Fatalf("streaming rebuilt the card %d times", builds)
			}
		})
	}
}
