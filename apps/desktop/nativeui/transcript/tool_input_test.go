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
	cases := []struct {
		tool, variant, input string
		want                 []string
	}{
		{"bash", "command", `{"command":"pnpm test","timeout":120}`, []string{"$ pnpm test", "timeout: 120"}},
		{"grep", "search", `{"path":"src","pattern":"needle"}`, []string{`"path"`, `"pattern"`}},
		{"subagent_spawn", "tool", `{"name":"reviewer","task":"review","model":"opus"}`, []string{`"name"`, `"task"`, `"model"`}},
		{"terminal_open", "tool", `{"command":"pnpm dev","title":"site"}`, []string{`"command"`, `"title"`}},
		{"board_view", "tool", `{"gridStep":50}`, []string{`"gridStep"`}},
		{"generate_images", "tool", `{"prompt":"lighthouse","size":"1024"}`, []string{`"prompt"`, `"size"`}},
	}
	for _, c := range cases {
		ts := theme.NewThemeState()
		st := NewState(nil, nil)
		entry := &session.ToolCallEntry{ToolName: c.tool, Variant: c.variant, Input: json.RawMessage(c.input), Path: "src"}
		tt := ui.NewTester(func() {
			viewToolCard(ts, st, nil, "k", entry, func() *session.ToolCallEntry { return entry })
		}, 640, 480)
		shown := strings.Join(tt.Texts(), "\n")
		for _, want := range c.want {
			if !strings.Contains(shown, want) {
				t.Errorf("%s card hides argument %s: %q", c.tool, want, shown)
			}
		}
		tt.Close()
	}
}
