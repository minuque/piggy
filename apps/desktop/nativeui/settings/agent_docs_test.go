package settings

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestRenderSkillsAndPromptsList(t *testing.T) {
	st := NewState(session.DefaultPreferences())
	st.Skills = gateway.SkillScopePayload{
		Skills: []gateway.SkillItem{{
			Name:        "show-me",
			Description: "用图解释当前话题",
			FilePath:    `C:\Users\lab\.pi\skills\show-me\SKILL.md`,
			Enabled:     true,
		}},
		EnableSkillCommands: true,
	}
	st.Prompts = gateway.PromptScopePayload{
		Prompts: []gateway.PromptTemplateItem{{
			Name:         "review",
			Description:  "审查当前改动",
			ArgumentHint: "<file>",
			FilePath:     `C:\Users\lab\.pi\prompts\review.md`,
			Enabled:      true,
		}},
	}
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			viewSkills(ts, st, nil, Actions{})
			viewPrompts(ts, st, nil, Actions{})
		})
	}, 900, 700)
	tt.Advance(time.Millisecond)
	if _, ok := tt.Find("/review"); !ok {
		t.Fatal("expected prompt row")
	}
	if !tt.HasText("用图解释当前话题") {
		t.Fatal("expected skill description")
	}
}
