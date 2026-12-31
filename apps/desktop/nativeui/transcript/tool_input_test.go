package transcript

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestExpandedToolCardShowsTheArgumentsAsTheToolGotThem(t *testing.T) {
	cases := []struct{ tool, variant, input string }{
		{"bash", "command", `{"command":"pnpm test","timeout":120}`},
		{"grep", "search", `{"path":"src","pattern":"needle"}`},
		{"subagent_spawn", "tool", `{"name":"reviewer","task":"review","model":"opus"}`},
		{"terminal_open", "tool", `{"command":"pnpm dev","title":"site"}`},
		{"board_view", "tool", `{"gridStep":50}`},
		{"generate_images", "tool", `{"prompt":"lighthouse","size":"1024"}`},
	}
	for _, c := range cases {
		ts := theme.NewThemeState()
		st := NewState(nil, nil)
		entry := &session.ToolCallEntry{ToolName: c.tool, Variant: c.variant, Input: json.RawMessage(c.input), Path: "src"}
		tt := ui.NewTester(func() {
			viewToolCard(ts, st, nil, "k", entry, func() *session.ToolCallEntry { return entry })
		}, 640, 480)
		shown := strings.Join(tt.Texts(), "\n")
		var args map[string]any
		if err := json.Unmarshal(entry.Input, &args); err != nil {
			t.Fatal(err)
		}
		for name := range args {
			if !strings.Contains(shown, `"`+name+`"`) {
				t.Errorf("%s card hides argument %q: %q", c.tool, name, shown)
			}
		}
		tt.Close()
	}
}
